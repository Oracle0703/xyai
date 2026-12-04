"""多站点同步脚本的共用部分：配置、psql/SSH 子进程、告警退避、脱敏。

只用标准库，兼容 Python 3.8（Ubuntu 20.04）。规则见
docs/features/multi-node-usage-sync-design-cn.md §6、§7.3。

约定：SyncError 及其子类的消息可以直接写日志和告警邮件，构造时不得带入快照内容。

配置文件（JSON，缺省 /opt/xyai-multi-site-sync/multi-site-sync.json，示例见 config.example.json）：
    psql.command          psql 命令及连接参数（列表）。脚本固定追加 -X -q -A -t -w -v ON_ERROR_STOP=1。
    psql.env              追加给 psql 的环境变量，如 PGPASSFILE；密码不写进本配置。
    psql.timeout_seconds  单次 psql 调用的超时，缺省 300。
    ssh.command           SSH 命令（列表），缺省 ["ssh"]。
    ssh.options           SSH 选项，缺省 BatchMode / IdentitiesOnly / StrictHostKeyChecking=yes 及超时保活。
    ssh.timeout_seconds   单次 SSH 调用的超时，缺省 600。
    sites[]               每个外站一项：site_id、first_date（该站首条用量的日期）、ssh_host、ssh_port、
                          ssh_user、usage_export_key（密钥 1 的私钥路径）、user_sync_key（密钥 2 的私钥路径）。
    alert                 enabled、smtp_host、smtp_port、smtp_security（ssl | starttls | none）、smtp_user、
                          smtp_password_file、from、to（列表）、subject_prefix、timeout_seconds、
                          backoff_seconds（同一告警键两次发信的最短间隔，缺省 3600）。
    state_file            告警退避状态文件，只记告警键和上次发信时间。
    lock_dir              进程锁目录，缺省取 state_file 所在目录。
"""
import json
import logging
import os
import re
import smtplib
import ssl
import subprocess
import tempfile
import time
from datetime import date, datetime, timedelta, timezone
from email.message import EmailMessage
from typing import Any, Callable, Dict, Iterable, List, Optional, Sequence

try:
    import fcntl
except ImportError:  # Windows 开发机跑单元测试时没有 fcntl，进程锁退化为不加锁
    fcntl = None

BEIJING = timezone(timedelta(hours=8))
DEFAULT_CONFIG_PATH = "/opt/xyai-multi-site-sync/multi-site-sync.json"
REDACTED = "[REDACTED]"
LOG = logging.getLogger("multi-site-sync")

PSQL_FIXED_ARGS = ["-X", "-q", "-A", "-t", "-w", "-v", "ON_ERROR_STOP=1"]
DEFAULT_SSH_OPTIONS = [
    "-o", "BatchMode=yes",
    "-o", "IdentitiesOnly=yes",
    "-o", "StrictHostKeyChecking=yes",
    "-o", "ConnectTimeout=10",
    "-o", "ServerAliveInterval=15",
    "-o", "ServerAliveCountMax=4",
]

_DATE_RE = re.compile(r"^(\d{4})-(\d{2})-(\d{2})$")
_SITE_ID_RE = re.compile(r"^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$")
_PSQL_VAR_RE = re.compile(r"^[a-z_][a-z0-9_]*$")
# 常见密码哈希前缀。远端文本里出现这类片段一律抹掉，即使它不是完整哈希。
_HASH_SHAPE_RE = re.compile(r"\$(?:2[abxy]?|argon2(?:id|i|d)?|pbkdf2[-\w]*|scrypt)\$[^\s\"',}\]]*")


class SyncError(Exception):
    """可安全写入日志与告警的错误。"""


class ConfigError(SyncError):
    pass


class LockBusy(SyncError):
    pass


class CommandError(SyncError):
    def __init__(self, message: str, returncode: Optional[int] = None) -> None:
        super().__init__(message)
        self.returncode = returncode


class CommandResult(object):
    __slots__ = ("returncode", "stdout", "stderr")

    def __init__(self, returncode: int, stdout: str = "", stderr: str = "") -> None:
        self.returncode = returncode
        self.stdout = stdout
        self.stderr = stderr


Runner = Callable[..., CommandResult]


def parse_date(text: Any) -> date:
    match = _DATE_RE.match(text) if isinstance(text, str) else None
    if not match:
        raise ValueError("expected YYYY-MM-DD")
    return date(int(match.group(1)), int(match.group(2)), int(match.group(3)))


def now_beijing() -> datetime:
    return datetime.now(BEIJING)


def one_line(text: Any, limit: int = 300) -> str:
    collapsed = " ".join(str(text).split())
    if len(collapsed) <= limit:
        return collapsed
    return collapsed[: limit - 3] + "..."


def first_error_line(stderr: str) -> str:
    lines = [line for line in (stderr or "").splitlines() if line.strip()]
    for line in lines:
        if "ERROR:" in line or "FATAL:" in line:
            return one_line(line)
    return one_line(lines[0]) if lines else "no error output"


class Redactor(object):
    """把已知密码哈希和形似哈希的片段从文本里抹掉。"""

    def __init__(self, secrets: Iterable[Any] = ()) -> None:
        unique = {s for s in secrets if isinstance(s, str) and len(s) >= 8}
        self._secrets = sorted(unique, key=len, reverse=True)

    def clean(self, text: Any) -> str:
        cleaned = str(text)
        for secret in self._secrets:
            cleaned = cleaned.replace(secret, REDACTED)
        return _HASH_SHAPE_RE.sub(REDACTED, cleaned)


def run_command(argv: Sequence[str], stdin_text: Optional[str] = None,
                timeout: Optional[float] = None, env: Optional[Dict[str, str]] = None) -> CommandResult:
    """运行子进程。异常消息只带程序名，不带参数和输入。"""
    program = os.path.basename(str(argv[0]))
    try:
        completed = subprocess.run(
            list(argv), input=stdin_text if stdin_text is not None else "",
            stdout=subprocess.PIPE, stderr=subprocess.PIPE,
            universal_newlines=True, encoding="utf-8", errors="replace",
            timeout=timeout, env=env,
        )
    except subprocess.TimeoutExpired:
        raise CommandError("%s timed out after %ss" % (program, timeout)) from None
    except OSError as exc:
        raise CommandError("cannot run %s: %s" % (program, exc.strerror or type(exc).__name__)) from None
    return CommandResult(completed.returncode, completed.stdout, completed.stderr)


class Psql(object):
    """通过可配置的 psql 命令访问本机库。

    值只走 psql 变量（:'name'）或 stdin，脚本文本是常量；脚本写进临时文件后用 -f 执行，
    这样 stdin 留给 \\copy ... from pstdin。临时文件只含 SQL，不含数据。
    """

    def __init__(self, psql_config: Dict[str, Any], runner: Runner = run_command) -> None:
        self.command = [str(part) for part in psql_config["command"]]
        self.timeout = float(psql_config.get("timeout_seconds", 300))
        self.env = None  # type: Optional[Dict[str, str]]
        extra_env = psql_config.get("env") or {}
        if extra_env:
            self.env = dict(os.environ)
            self.env.update({str(k): str(v) for k, v in extra_env.items()})
        self.runner = runner

    def run(self, script: str, variables: Optional[Dict[str, Any]] = None,
            stdin_text: Optional[str] = None) -> str:
        argv = self.command + PSQL_FIXED_ARGS
        for name in sorted(variables or {}):
            if not _PSQL_VAR_RE.match(name):
                raise SyncError("invalid psql variable name: %s" % name)
            argv += ["-v", "%s=%s" % (name, (variables or {})[name])]
        handle, path = tempfile.mkstemp(prefix="multi-site-sync-", suffix=".sql")
        try:
            with os.fdopen(handle, "w", encoding="utf-8", newline="\n") as out:
                out.write(script)
            result = self.runner(argv + ["-f", path], stdin_text=stdin_text,
                                 timeout=self.timeout, env=self.env)
        finally:
            try:
                os.unlink(path)
            except OSError:
                pass
        if result.returncode != 0:
            raise CommandError("psql exited %d: %s" % (result.returncode, first_error_line(result.stderr)),
                               returncode=result.returncode)
        return result.stdout


def ssh_argv(ssh_config: Optional[Dict[str, Any]], site: Dict[str, Any], key_path: str,
             remote_command: Optional[str] = None) -> List[str]:
    config = ssh_config or {}
    argv = [str(part) for part in config.get("command", ["ssh"])]
    argv += [str(part) for part in config.get("options", DEFAULT_SSH_OPTIONS)]
    argv += ["-T", "-i", str(key_path), "-p", str(site["ssh_port"]),
             "%s@%s" % (site["ssh_user"], site["ssh_host"])]
    if remote_command:
        argv.append(remote_command)
    return argv


def ssh_timeout(config: Dict[str, Any]) -> float:
    return float((config.get("ssh") or {}).get("timeout_seconds", 600))


def _require(condition: bool, message: str) -> None:
    if not condition:
        raise ConfigError(message)


def validate_config(config: Any) -> Dict[str, Any]:
    _require(isinstance(config, dict), "config must be a JSON object")
    psql = config.get("psql")
    _require(isinstance(psql, dict) and isinstance(psql.get("command"), list) and len(psql["command"]) > 0,
             "psql.command must be a non-empty list")
    sites = config.get("sites")
    _require(isinstance(sites, list) and len(sites) > 0, "sites must be a non-empty list")
    seen = set()
    for site in sites:
        _require(isinstance(site, dict), "each site must be an object")
        site_id = site.get("site_id")
        _require(isinstance(site_id, str) and bool(_SITE_ID_RE.match(site_id)), "invalid site_id")
        _require(site_id not in seen, "duplicate site_id: %s" % site_id)
        seen.add(site_id)
        try:
            parse_date(site.get("first_date"))
        except ValueError:
            raise ConfigError("site %s: first_date must be YYYY-MM-DD" % site_id) from None
        for key in ("ssh_host", "ssh_user", "usage_export_key", "user_sync_key"):
            _require(isinstance(site.get(key), str) and site[key] != "", "site %s: %s is required" % (site_id, key))
        port = site.get("ssh_port")
        _require(isinstance(port, int) and not isinstance(port, bool) and 0 < port < 65536,
                 "site %s: ssh_port must be an integer" % site_id)
    return config


def load_config(path: str) -> Dict[str, Any]:
    try:
        with open(path, "r", encoding="utf-8") as handle:
            config = json.load(handle)
    except OSError as exc:
        raise ConfigError("cannot read config %s: %s" % (path, exc.strerror or type(exc).__name__)) from None
    except ValueError:
        raise ConfigError("config %s is not valid JSON" % path) from None
    return validate_config(config)


def select_sites(config: Dict[str, Any], site_id: Optional[str]) -> List[Dict[str, Any]]:
    sites = list(config["sites"])
    if site_id is None:
        return sites
    chosen = [site for site in sites if site["site_id"] == site_id]
    if not chosen:
        raise ConfigError("unknown site: %s" % site_id)
    return chosen


def send_mail(alert_config: Dict[str, Any], subject: str, body: str) -> None:
    recipients = [str(item) for item in alert_config.get("to", [])]
    message = EmailMessage()
    message["From"] = str(alert_config["from"])
    message["To"] = ", ".join(recipients)
    message["Subject"] = subject
    message.set_content(body)
    host = str(alert_config["smtp_host"])
    port = int(alert_config.get("smtp_port", 465))
    timeout = float(alert_config.get("timeout_seconds", 20))
    security = str(alert_config.get("smtp_security", "ssl"))
    password = ""
    password_file = alert_config.get("smtp_password_file")
    if password_file:
        with open(str(password_file), "r", encoding="utf-8") as handle:
            password = handle.read().strip()
    if security == "ssl":
        server = smtplib.SMTP_SSL(host, port, timeout=timeout, context=ssl.create_default_context())
    else:
        server = smtplib.SMTP(host, port, timeout=timeout)
    try:
        if security == "starttls":
            server.starttls(context=ssl.create_default_context())
        user = str(alert_config.get("smtp_user") or "")
        if user:
            server.login(user, password)
        server.send_message(message)
    finally:
        try:
            server.quit()
        except Exception:  # 连接已断开时 quit 会抛错，邮件是否发出以上面为准
            pass


class Alerter(object):
    """带退避去重的邮件告警。状态文件记录每个告警键上次发信时间。"""

    def __init__(self, alert_config: Optional[Dict[str, Any]], state_path: Optional[str],
                 send: Callable[[Dict[str, Any], str, str], None] = send_mail,
                 clock: Callable[[], float] = time.time) -> None:
        self.config = dict(alert_config or {})
        self.state_path = state_path
        self.send = send
        self.clock = clock
        self.backoff = float(self.config.get("backoff_seconds", 3600))
        self.prefix = str(self.config.get("subject_prefix", "[multi-site-sync]"))
        self.enabled = bool(self.config.get("enabled", True)) and bool(self.config.get("to"))
        self._memory = {}  # type: Dict[str, float]

    def _load(self) -> Dict[str, float]:
        if not self.state_path:
            return dict(self._memory)
        try:
            with open(self.state_path, "r", encoding="utf-8") as handle:
                data = json.load(handle)
        except (OSError, ValueError):
            return {}
        alerts = data.get("alerts") if isinstance(data, dict) else None
        if not isinstance(alerts, dict):
            return {}
        return {str(key): float(value) for key, value in alerts.items()
                if isinstance(value, (int, float)) and not isinstance(value, bool)}

    def _save(self, alerts: Dict[str, float]) -> None:
        if not self.state_path:
            self._memory = dict(alerts)
            return
        try:
            directory = os.path.dirname(self.state_path)
            if directory:
                os.makedirs(directory, exist_ok=True)
            temp = self.state_path + ".tmp"
            with open(temp, "w", encoding="utf-8", newline="\n") as handle:
                json.dump({"version": 1, "alerts": alerts}, handle, sort_keys=True)
                handle.write("\n")
            os.replace(temp, self.state_path)
        except OSError as exc:
            LOG.error("cannot write alert state: %s", exc.strerror or type(exc).__name__)

    def alert(self, key: str, subject: str, body: str) -> bool:
        """发一封告警。同一个键在退避时间内只发一次；返回是否真的发出。"""
        now = self.clock()
        alerts = self._load()
        last = alerts.get(key)
        if last is not None and now - last < self.backoff:
            LOG.info("alert suppressed by backoff: %s", key)
            return False
        if not self.enabled:
            LOG.warning("alert not mailed (alert disabled or no recipients): %s: %s", key, one_line(subject))
            return False
        try:
            self.send(self.config, "%s %s" % (self.prefix, subject), body)
        except Exception as exc:  # 发信失败不能让同步本身变成另一种失败
            LOG.error("alert mail failed for %s: %s", key, type(exc).__name__)
            return False
        alerts[key] = now
        self._save(alerts)
        return True

    def clear(self, prefix: str) -> None:
        """恢复正常后清掉该前缀下的告警键，下次再出问题立即发信。"""
        alerts = self._load()
        kept = {key: value for key, value in alerts.items() if not key.startswith(prefix)}
        if len(kept) != len(alerts):
            self._save(kept)


def acquire_lock(path: str) -> Any:
    """同一脚本不并发运行。返回的句柄要保持到进程结束。"""
    if fcntl is None:
        return None
    directory = os.path.dirname(path)
    if directory:
        os.makedirs(directory, exist_ok=True)
    handle = open(path, "a+")
    try:
        fcntl.flock(handle, fcntl.LOCK_EX | fcntl.LOCK_NB)
    except OSError:
        handle.close()
        raise LockBusy("another run holds %s" % path) from None
    return handle


def lock_path(config: Dict[str, Any], name: str) -> str:
    directory = config.get("lock_dir")
    if not directory:
        state = config.get("state_file")
        directory = os.path.dirname(state) if state else tempfile.gettempdir()
    return os.path.join(str(directory), name)


def setup_logging(verbose: bool) -> None:
    logging.basicConfig(level=logging.DEBUG if verbose else logging.INFO,
                        format="%(asctime)s %(levelname)s %(name)s %(message)s")
