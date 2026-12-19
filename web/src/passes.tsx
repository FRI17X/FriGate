import { useEffect, useState } from "react";
import type { Resource } from "./main";
import { request } from "./portal";
import type { Status } from "./connection";
const phases: Record<string, string> = {
  switching: "正在更新 IP",
  queued: "等待写入",
  checking: "正在核实",
  ready: "规则已生效",
  covered: "已有规则覆盖，无需新增，倒计时不影响原规则",
  failed: "未放行，请查审计",
  rollback: "回收待核实",
  checkingRemoval: "核对回收中",
  removing: "正在回收",
  removed: "规则已清除",
};
type Pass = {
  Group: string;
  Phase: string;
  ID: number;
  Owner: string;
  RID: number;
  Minutes: number;
  Until: number;
  Status: string;
};
const labels: Record<string, string> = {
  invited: "待绑定",
  bound: "已绑定",
  paused: "已暂停",
  revoked: "已吊销",
  expired: "已过期",
};
export default function Passes({ resources }: { resources: Resource[] }) {
  const [cloud, configure] = useState<Status>();
  const [list, set] = useState<Pass[]>([]),
    [rid, choose] = useState(resources[0].ID),
    [code, show] = useState(""),
    [err, warn] = useState(""),
    [busy, lock] = useState(false),
    [custom, customize] = useState(false),
    [copied, copy] = useState(false);

  async function refresh() {
    try {
      set(await request("admin/passes"));
      configure(await request("admin/cloud/connection"));
    } catch {
      warn("无法读取通行证，请刷新后重试。");
    }
  }
  useEffect(() => {
    void refresh();
    const t = setInterval(refresh, 5000);
    return () => clearInterval(t);
  }, []);
  async function apply(Action: string, ID?: number, form?: HTMLFormElement) {
    if (
      ID &&
      Action !== "resume" &&
      !confirm(
        Action === "delete"
          ? "删除 " +
              list.find((p) => p.ID === ID)?.Owner +
              " 的通行证？将立即停用并回收临时规则，保留审计记录。"
          : Action === "pause"
            ? "暂停后将回收临时规则。恢复后，使用人可在原浏览器一键放行当前 IP。继续吗？"
            : "将立即停用原通行证并收回当前授权，继续吗？",
      )
    )
      return;
    warn("");
    lock(true);
    try {
      const data = form ? Object.fromEntries(new FormData(form)) : {};
      const res = await request("admin/passes", {
        Action,
        ID,
        Name: data.name,
        RID: rid,
        Group: cloud?.Group,
        Region: cloud?.Region,
        Minutes: Number(data.customMinutes ?? data.minutes),
      });
      show(res.code);
      copy(false);
      form?.reset();
      customize(false);
      await refresh();
    } catch {
      warn("操作失败，请刷新后核对通行证状态。");
    } finally {
      lock(false);
    }
  }
  return (
    <div className="tickets">
      <div className="heading">
        <h1>通行证</h1>
      </div>
      <p>
        {cloud?.Group
          ? "真实放行 · " + cloud.Region + " · " + cloud.Group
          : cloud?.Source === "sample"
            ? "当前为模拟环境。要真实放行，请先在阿里云连接中选择安全组。"
            : "请先连接阿里云并选择安全组。"}
      </p>
      {err && <p role="alert">{err}</p>}
      {code ? (
        <div className="box issue">
          <strong>邀请码仅显示这一次，请私下发送给本人。24 小时内有效。</strong>
          <input
            aria-label="邀请码"
            readOnly
            value={code}
            onFocus={(e) => e.target.select()}
          />
          <button
            className="primary"
            onClick={async () => {
              try {
                await navigator.clipboard.writeText(code);
                copy(true);
              } catch {
                warn("请手动复制邀请码。");
              }
            }}
          >
            {copied ? "已复制" : "复制邀请码"}
          </button>
          <button className="outline" onClick={() => show("")}>
            完成
          </button>
        </div>
      ) : (
        <form
          className="box issue"
          onSubmit={(e) => {
            e.preventDefault();
            void apply("create", undefined, e.currentTarget);
          }}
        >
          <label>
            使用人
            <input
              name="name"
              required
              maxLength={20}
              placeholder="成员代号（避免使用真名）"
            />
          </label>
          <label>
            访问资源
            <select
              value={rid}
              onChange={(e) => choose(Number(e.target.value))}
            >
              {resources.map((r) => (
                <option value={r.ID} key={r.ID}>
                  {r.Name} · {r.Ports}
                </option>
              ))}
            </select>
          </label>
          <label>
            单次时长
            <select
              onChange={(e) => customize(e.target.value === "custom")}
              name="minutes"
              defaultValue={10080}
            >
              {[60, 480, 1440, 10080].map((m) => (
                <option key={m} value={m}>
                  {m < 60
                    ? m + " 分钟"
                    : m < 1440
                      ? m / 60 + " 小时"
                      : m / 1440 + " 天"}
                </option>
              ))}
              <option value="custom">自定义分钟数</option>
            </select>
          </label>
          {custom && (
            <label>
              分钟数
              <input
                type="number"
                required
                min={1}
                max={10080}
                name="customMinutes"
                placeholder="1–10080"
              />
            </label>
          )}
          <button
            disabled={
              busy || !cloud || (!cloud.Group && cloud.Source !== "sample")
            }
            className="primary"
          >
            生成邀请码
          </button>
        </form>
      )}
      <p>
        一张通行证绑定一个浏览器，有效期 90
        天。更换浏览器或清除数据后，请重新签发。
      </p>
      <div className="box" style={{ overflowX: "auto" }}>
        <table>
          <thead>
            <tr>
              {["使用人", "访问资源", "状态", "到期时间", "操作"].map((t) => (
                <th key={t}>{t}</th>
              ))}
            </tr>
          </thead>
          <tbody>
            {list.map((p) => (
              <tr key={p.ID}>
                <td>{p.Owner}</td>
                <td>
                  {resources.find((r) => r.ID === p.RID)?.Name} ·{" "}
                  {p.Minutes % 60 !== 0 || p.Minutes < 60
                    ? p.Minutes + " 分钟"
                    : p.Minutes % 1440 === 0
                      ? p.Minutes / 1440 + " 天"
                      : p.Minutes / 60 + " 小时"}
                  <br />
                  <small>{p.Group || "模拟环境"}</small>
                </td>
                <td>
                  {labels[p.Status]}
                  <br />
                  <small>
                    {p.Status === "bound" && p.Phase === "removed"
                      ? "可重新授权当前 IP"
                      : phases[p.Phase]}
                  </small>
                </td>
                <td>
                  {p.Status === "revoked"
                    ? "—"
                    : new Date(p.Until * 1000).toLocaleString("zh-CN", {
                        hour12: false,
                      })}
                </td>
                <td>
                  {p.Status !== "revoked" && !code && (
                    <>
                      {p.Status === "bound" && (
                        <button
                          disabled={busy}
                          onClick={() => apply("pause", p.ID)}
                        >
                          暂停
                        </button>
                      )}
                      {p.Status === "paused" && (
                        <button
                          disabled={busy}
                          onClick={() => apply("resume", p.ID)}
                        >
                          恢复
                        </button>
                      )}
                      <button
                        disabled={busy}
                        onClick={() => apply("rebind", p.ID)}
                      >
                        重新签发
                      </button>
                      <button
                        disabled={busy}
                        onClick={() => apply("revoke", p.ID)}
                      >
                        吊销
                      </button>
                    </>
                  )}
                  {!code && (
                    <button
                      disabled={busy}
                      onClick={() => apply("delete", p.ID)}
                    >
                      删除
                    </button>
                  )}
                </td>
              </tr>
            ))}
          </tbody>
        </table>
        {!list.length && (
          <div style={{ padding: 36, textAlign: "center" }}>还没有通行证</div>
        )}
      </div>
    </div>
  );
}
