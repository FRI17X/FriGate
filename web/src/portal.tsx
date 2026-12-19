import { IPCheck } from "./member";
import React, { useState, useEffect, useRef } from "react";
import * as Dialog from "@radix-ui/react-dialog";
import {
  Check,
  Copy,
  Clock3,
  ShieldCheck,
  LockKeyhole,
  Sun,
  Moon,
  KeyRound,
  Server,
  Database,
  Monitor,
  Globe,
  ArrowLeft,
  ArrowRight,
  X,
  CheckCheck,
  History,
  ChevronDown,
} from "lucide-react";
import "./portal.css";
import type { State, Resource, Grant } from "./main";

export async function request(url: string, body?: object) {
  const result = await fetch(
    "./api/" + url,
    body
      ? {
          method: "POST",
          headers: {
            "Content-Type": "application/json",
            "X-FriGate": "local",
          },
          body: JSON.stringify(body),
        }
      : {},
  );
  if (result.status === 429 && url === "session")
    throw Error(
      "登录尝试过于频繁，请在 " +
        (Number(result.headers.get("Retry-After")) || 2) +
        " 秒后重试。",
    );
  if (
    result.status === 401 &&
    (["state", "change"].includes(url) || url.startsWith("admin/"))
  )
    location.reload();
  if (!result.ok) throw Error(String(result.status));
  return result.status === 204 ? null : result.json();
}
export function Logo() {
  return (
    <div className="p-brand">
      <svg width="30" height="34" viewBox="0 0 34 36">
        <path
          d="M3 31V8L18 1 32 8V29L24 33V13L18 10 11 13V34Z"
          fill="#ff6b30"
        />
        <path d="M14 15 21 12V31L14 35Z" fill="currentColor" />
      </svg>
      FriGate
    </div>
  );
}
export function AdminGate({ children }: { children: React.ReactNode }) {
  const [auth, update] = useState<{ authenticated: boolean; setup: boolean }>(),
    [err, warn] = useState(""),
    [busy, lock] = useState(false);
  useEffect(() => {
    document.title = "FriGate · 管理空间";
    request("session")
      .then(update)
      .catch(() => warn("连接失败，请重新加载"));
  }, []);
  if (auth?.authenticated) return children;
  return (
    <div className="portal auth">
      <form
        className="pass"
        onSubmit={async (e) => {
          e.preventDefault();
          let form = new FormData(e.currentTarget),
            Password = String(form.get("pass"));
          if (auth?.setup && Password !== form.get("again"))
            return warn("两次输入不一致");
          if (new TextEncoder().encode(Password).length > 72)
            return warn("密码最长为 72 字节");
          lock(true);
          try {
            await request("session", {
              Action: auth?.setup ? "setup" : "login",
              Password,
            });
            update({ authenticated: true, setup: false });
          } catch (e) {
            warn(
              (e as Error).message.startsWith("登录尝试过于频繁")
                ? (e as Error).message
                : "登录失败，请检查密码或刷新页面重试",
            );
          } finally {
            lock(false);
          }
        }}
      >
        <Logo />
        <h1>{auth?.setup ? "设置管理员密码" : "管理员登录"}</h1>
        <p>
          {auth?.setup
            ? "首次使用，请设置至少 12 个字符的独立密码，并保存在密码管理器中。"
            : "登录后可签发通行证、管理资源和连接阿里云。"}
        </p>
        <input
          name="pass"
          type="password"
          placeholder="管理员密码"
          required
          minLength={12}
          autoComplete={auth?.setup ? "new-password" : "current-password"}
        />
        {auth?.setup && (
          <input
            name="again"
            placeholder="再次输入密码"
            type="password"
            autoComplete="new-password"
            required
          />
        )}
        {err && <p role="alert">{err}</p>}
        <button disabled={!auth || busy} className="cta">
          {auth?.setup ? "设置并进入后台" : "登录"}
        </button>
        <a href="./">返回用户端</a>
      </form>
    </div>
  );
}
function Seal({ green }: { green: boolean }) {
  return (
    <svg className="seal" viewBox="0 0 132 112" aria-hidden="true">
      <defs>
        <linearGradient id="s1" x2=".8" y2="1">
          <stop stopColor={green ? "#83e7cf" : "#ffc392"} />
          <stop offset=".48" stopColor={green ? "#2ac79c" : "#ff8443"} />
          <stop offset="1" stopColor={green ? "#038367" : "#e84910"} />
        </linearGradient>
        <linearGradient id="s2" x2=".15" y2="1">
          <stop stopColor="white" stopOpacity=".85" />
          <stop offset="1" stopColor="white" stopOpacity=".06" />
        </linearGradient>
      </defs>
      <ellipse
        cx="66"
        cy="95"
        rx="31"
        ry="5"
        fill={green ? "#22b394" : "#ec6929"}
        opacity=".28"
        style={{ filter: "blur(5px)" }}
      />
      <g className="float">
        <path
          d="M66 7Q86 20 107 23V54Q107 84 66 103Q25 84 25 54V23Q46 20 66 7"
          fill="url(#s1)"
          stroke="white"
          strokeWidth="2"
        />
        <path
          d="M66 14Q85 26 100 28V54Q100 79 66 95Q32 79 32 54V28Q47 26 66 14"
          fill="none"
          stroke="url(#s2)"
          strokeWidth="2"
        />
        <path
          d="M66 14V95Q32 79 32 54V28Q47 26 66 14"
          fill="url(#s2)"
          opacity=".32"
        />
        <path
          d="M50 53 61 64 84 40"
          fill="none"
          stroke="#ad3d1240"
          strokeWidth="8"
          strokeLinecap="round"
          strokeLinejoin="round"
          transform="translate(0 3)"
        />
        <path
          d="M50 53 61 64 84 40"
          fill="none"
          stroke="white"
          strokeWidth="8"
          strokeLinecap="round"
          strokeLinejoin="round"
        />
      </g>
    </svg>
  );
}
const phases: Record<string, string> = {
  switching: "正在更新 IP",
  queued: "等待写入",
  checking: "正在核实",
  ready: "规则已生效",
  covered: "已有规则覆盖，无需新增，倒计时不影响原规则",
  failed: "放行失败",
  rollback: "回收待核实",
  checkingRemoval: "核对回收中",
  removing: "正在回收",
  removed: "规则已清除",
};
const labels: Record<string, string> = {
  active: "已授权",
  pending: "待审批",
  rejected: "已拒绝",
  expired: "已到期",
  revoked: "已撤销",
  cancelled: "已取消",
};
function time(n: number) {
  return [Math.floor(n / 3600), Math.floor(n / 60) % 60, n % 60]
    .map((x) => String(Math.max(0, x)).padStart(2, "0"))
    .join(":");
}
function ResourceName({ r }: { r: Resource }) {
  const Icon = (
    {
      TCP: Server,
      MySQL: Database,
      SSH: Server,
      RDP: Monitor,
      HTTPS: Globe,
    } as Record<string, typeof Server>
  )[r.Kind];
  return (
    <>
      <span className={"type " + r.Kind}>
        <Icon size={19} />
      </span>
      <span className="r-name">
        {r.Name}
        <small>TCP {r.Ports}</small>
      </span>
    </>
  );
}
export default function Portal({ member }: { member: string }) {
  const [account, profile] = useState(false);
  const [reason, explain] = useState("");
  const [data, set] = useState<State>(),
    [m, duration] = useState(60),
    [view, change] = useState("apply"),
    [mode, modal] = useState(""),
    [dark, theme] = useState(() => localStorage.getItem("fg:theme") === "dark"),
    [copied, copy] = useState(false),
    [ids, target] = useState<number[]>([]),
    [busy, lock] = useState(false),
    [error, warn] = useState(""),
    [offline, fail] = useState(false),
    [recent, show] = useState<number[]>([]),
    [tick, now] = useState(Date.now()),
    epoch = useRef(0),
    stamp = useRef(0),
    first = useRef(true);
  function receive(d: State) {
    set(d);
    fail(false);
    stamp.current = Date.now();
    now(stamp.current);
    if (first.current) {
      first.current = false;
      const r = d.Resources[0];
      duration(r.Limit);
      if (d.Grants.some((g) => ["active", "pending"].includes(g.Status)))
        change("mine");
    }
  }
  useEffect(() => {
    let stop = false,
      loading = false;
    async function refresh() {
      if (loading || document.hidden) return;
      loading = true;
      const v = epoch.current;
      try {
        const d = await request("state");
        if (!stop && v === epoch.current) receive(d);
      } catch {
        if (!stop) fail(true);
      } finally {
        loading = false;
      }
    }
    refresh();
    let timer = setInterval(refresh, 3500),
      clock = setInterval(() => now(Date.now()), 500);
    document.addEventListener("visibilitychange", refresh);
    return () => {
      stop = true;
      clearInterval(timer);
      clearInterval(clock);
      document.removeEventListener("visibilitychange", refresh);
    };
  }, []);
  if (!data)
    return (
      <div className="loading">
        {offline ? "服务暂时不可用，正在重试…" : "正在读取通行证…"}
      </div>
    );
  const { Grants, Resources, IP, Now, Live } = data;
  const confirmed = (g: Grant) =>
    g.Status === "active" && (!g.Phase || g.Phase === "ready");
  const phase = (g: Grant) =>
    g.Phase === "ready" && g.Status !== "active"
      ? "正在回收"
      : phases[g.Phase] || labels[g.Status];
  const active = Grants.filter((g) => g.Status === "active"),
    pending = Grants.filter((g) => g.Status === "pending"),
    live = [...active, ...pending];
  const available = Resources.filter(
    (r) => !live.some((g) => g.Resource === r.ID),
  );
  const selected = available;
  const review = selected.some((r) => r.Review);
  const limit = Math.min(10080, ...selected.map((r) => r.Limit)),
    value = Math.min(limit, m);
  const granted = Grants.filter((g) => recent.includes(g.ID));
  const current = Now + Math.floor((tick - stamp.current) / 1000);
  const remaining = (g: Grant) => Math.max(0, g.Expires - current);
  const title = (
    {
      apply: "确认申请",
      cancel: "取消申请",
      revoke: ids.length > 1 ? "撤销全部授权" : "撤销授权",
      extend: "延长授权",
    } as Record<string, string>
  )[mode];
  const affected = Grants.filter((g) => ids.includes(g.ID));
  const navigate = (key: string) => {
    change(key);
    warn("");
    window.scrollTo(0, 0);
  };
  const ask = (action: string, keys: number[]) => {
    warn("");
    target(keys);
    modal(action);
  };
  const byId = (id: number) => Resources.find((r) => r.ID === id)!;
  async function submit(action: string, keys: number[]) {
    if (busy || offline) return;
    lock(true);
    warn("");
    try {
      const next: State = await request("change", {
        Action: action,
        ...(["apply", "revoke"].includes(action)
          ? { IDs: keys }
          : { ID: keys[0] }),
        Minutes: value,
        Reason: action === "apply" && review ? reason.trim() : "",
      });
      epoch.current++;
      receive(next);
      modal("");
      if (action === "apply" || action === "update") {
        show(next.Grants.slice(0, keys.length).map((g) => g.ID));
        explain("");

        navigate("result");
      }
    } catch {
      warn(
        Live
          ? "操作未完成，请检查公网 IP 和阿里云连接。"
          : "状态已变化或网络异常，请核对授权记录后再试。",
      );
    } finally {
      lock(false);
    }
  }
  function grantRow(g: Grant) {
    const r = byId(g.Resource);
    return (
      <div className="grant" key={g.ID}>
        <div className="resource">
          <ResourceName r={r} />
          <b className={"flag " + g.Status}>{phase(g)}</b>
        </div>
        {g.CIDR && <small>{g.CIDR}</small>}
        {g.Status === "active" &&
          g.Phase === "ready" &&
          Live &&
          (!data?.Remote || (IP && g.CIDR.split("/")[0] !== IP)) && (
            <button
              className="cta"
              disabled={busy || offline}
              onClick={() => submit("update", [g.Resource])}
            >
              {data?.Remote ? "更新为当前 IP · " + IP : "更新当前 IP"}
            </button>
          )}
        <div className="details">
          {g.Status === "active" ? (
            <>
              <span>
                <Clock3 size={14} />{" "}
                {remaining(g) ? time(remaining(g)) : "正在核对到期状态"}
              </span>
              <button onClick={() => ask("revoke", [g.ID])}>撤销</button>
            </>
          ) : (
            <>
              <span>
                {new Date(g.Created * 1000).toLocaleString("zh-CN", {
                  hour12: false,
                })}
              </span>
              {g.Status === "pending" && (
                <button onClick={() => ask("cancel", [g.ID])}>取消申请</button>
              )}
            </>
          )}
        </div>
      </div>
    );
  }
  const success = granted.some(confirmed),
    waiting = granted.some((g) => g.Status === "pending");
  return (
    <div className={"portal " + (dark ? "night" : "")}>
      <div className="p-top">
        <button onClick={() => navigate("apply")}>
          <Logo />
        </button>
        <em>{Live ? "阿里云" : "模拟环境"}</em>
        <div className="grow" />
        <button
          className="my"
          onClick={() => navigate(view === "mine" ? "apply" : "mine")}
        >
          <KeyRound size={16} />
          {view === "mine" ? "申请访问" : "我的授权"}
          {live.length > 0 && <b>{live.length}</b>}
        </button>
        <button
          aria-label={dark ? "浅色模式" : "深色模式"}
          onClick={() => {
            theme(!dark);
            localStorage.setItem("fg:theme", dark ? "light" : "dark");
          }}
        >
          {dark ? <Sun size={19} /> : <Moon size={19} />}
        </button>
        <button
          className="avatar"
          aria-label="通行证信息"
          aria-expanded={account}
          onClick={() => profile(!account)}
        >
          {member[0].toUpperCase()}
        </button>
        {account && (
          <div className="account">
            <IPCheck />
            <strong>{member}</strong>此浏览器已绑定
          </div>
        )}
      </div>
      <div className="pass">
        <div className="landscape">
          <svg
            viewBox="0 0 560 210"
            preserveAspectRatio="none"
            className="hills"
            aria-hidden="true"
          >
            {Array.from({ length: 24 }, (_, i) => (
              <path
                key={i}
                d={
                  "M-5 " +
                  (68 + i * 5) +
                  " Q50 " +
                  (18 + i * 8) +
                  " 129 " +
                  (111 + i * 4) +
                  " T300 " +
                  (163 + i * 3) +
                  " T460 " +
                  (86 + i * 6) +
                  " T580 " +
                  (47 + i * 6)
                }
                fill="none"
                stroke="currentColor"
                opacity={0.14 + i * 0.008}
                strokeWidth=".85"
              />
            ))}
          </svg>
          <Seal green={view === "result" && success} />
          {view === "apply" ? (
            <>
              <div className="caption">
                <i />
                {Live ? "阿里云" : "模拟环境"}
              </div>
              <h1>
                {Live ? (data.Remote ? IP || "未识别地址" : "临时放行") : IP}
              </h1>
            </>
          ) : (
            <>
              <h1>
                {view === "mine"
                  ? "我的授权"
                  : view === "history"
                    ? "授权历史"
                    : success
                      ? Live
                        ? "规则已生效"
                        : "模拟授权成功"
                      : granted.length
                        ? phase(granted[0])
                        : "授权记录"}
              </h1>
              <div className="caption">
                {Live ? "临时访问" : IP + " · 模拟环境"}
              </div>
            </>
          )}
        </div>
        <div className="p-content">
          {offline && <p role="alert">连接中断，显示上次状态。正在重试…</p>}
          {!mode && error && <p role="alert">{error}</p>}
          {view === "apply" ? (
            <>
              {available.length > 0 && (
                <>
                  <div className="p-label">
                    访问资源
                    <div className="grow" />
                  </div>
                  <div className="options">
                    {available.map((r) => (
                      <div
                        key={r.ID}
                        className="resource quick"
                        style={{ cursor: "default" }}
                      >
                        <ResourceName r={r} />
                        <span
                          className={"policy " + (r.Review ? "review" : "")}
                        >
                          {r.Review ? "需审批" : "自动授权"}
                        </span>
                      </div>
                    ))}
                  </div>
                </>
              )}
              {!available.length ? (
                <div className="none">
                  已有授权或处理中。
                  <button onClick={() => navigate("mine")}>查看我的授权</button>
                </div>
              ) : (
                <>
                  <label className="quick-time">
                    <Clock3 size={16} />
                    授权时长
                    <div className="grow" />
                    <strong>
                      {value % 60 !== 0 || value < 60
                        ? value + " 分钟"
                        : value % 1440 !== 0
                          ? value / 60 + " 小时"
                          : value / 1440 + " 天"}
                    </strong>
                  </label>
                  {Live && (
                    <p>
                      {data.Remote
                        ? "将为上方公网 IP 添加临时入站规则。使用代理时请核对地址。"
                        : "将通过 ipify 查询本机出口 IPv4，并为该地址添加真实入站规则。"}
                    </p>
                  )}
                  <button
                    className="cta"
                    disabled={
                      busy ||
                      offline ||
                      (Live && data.Remote && !IP) ||
                      !selected.length ||
                      selected.length > 50 ||
                      (review && !reason.trim())
                    }
                    onClick={() =>
                      submit(
                        "apply",
                        selected.map((r) => r.ID),
                      )
                    }
                  >
                    <LockKeyhole size={17} />
                    {busy ? "正在提交…" : Live ? "放行当前公网 IP" : "一键授权"}
                    {selected.length > 1 ? " · " + selected.length + " 项" : ""}
                  </button>
                  <div className="note">
                    <ShieldCheck size={14} />
                    {Live ? "授权到期自动回收" : "仅模拟授权，到期自动回收"}
                  </div>
                </>
              )}
            </>
          ) : (
            <>
              {(view === "history"
                ? Grants
                : view === "mine"
                  ? live
                  : granted
              ).map(grantRow)}
              {view === "mine" && !live.length && <p>暂无生效的授权。</p>}
              {view === "mine" && (
                <div className="actions">
                  <button onClick={() => navigate("history")}>
                    <History size={15} />
                    授权历史
                  </button>
                  {active.length > 1 && (
                    <button
                      onClick={() =>
                        ask(
                          "revoke",
                          active.map((g) => g.ID),
                        )
                      }
                    >
                      撤销全部授权
                    </button>
                  )}
                </div>
              )}
              <button
                className="cta"
                onClick={() => navigate(view === "mine" ? "apply" : "mine")}
              >
                <ArrowLeft size={16} />
                {view === "mine" ? "返回申请页" : "我的授权"}
              </button>
            </>
          )}
        </div>
      </div>
      <div className="powered">
        Powered by <strong>FriGate</strong>
      </div>
      <Dialog.Root
        open={!!mode}
        onOpenChange={(v) => {
          if (!v && !busy) {
            modal("");
            warn("");
          }
        }}
      >
        <Dialog.Portal>
          <Dialog.Overlay className="overlay" />
          <Dialog.Content
            className={"portal prompt " + (dark ? "night" : "")}
            aria-describedby={undefined}
          >
            <Dialog.Title>{title}</Dialog.Title>
            <Dialog.Close disabled={busy} aria-label="关闭" className="close">
              <X size={19} />
            </Dialog.Close>
            <form
              onSubmit={(e) => {
                e.preventDefault();
                submit(mode, ids);
              }}
            >
              <p>{Live ? "临时访问" : IP + " · 模拟环境"}</p>
              {affected.map((g) => (
                <p key={g.ID}>{byId(g.Resource).Name}</p>
              ))}
              {mode === "extend" && affected[0] && (
                <p>
                  在原到期时间上增加{" "}
                  {Math.min(
                    60,
                    byId(affected[0].Resource).Limit - affected[0].Minutes,
                  )}{" "}
                  分钟。
                </p>
              )}
              {error && <p role="alert">{error}</p>}
              <button className="cta" disabled={busy || offline}>
                {busy ? "处理中…" : title}
                <ArrowRight size={16} />
              </button>
            </form>
          </Dialog.Content>
        </Dialog.Portal>
      </Dialog.Root>
    </div>
  );
}
