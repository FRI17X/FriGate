import { useState, useEffect } from "react";
import * as Dialog from "@radix-ui/react-dialog";
import { ShieldCheck, X, Eye, ArrowRight, RotateCw } from "lucide-react";
import { request } from "./portal";
import type { Resource, Grant } from "./main";
import "./cloud.css";
type Groups = {
  Source: string;
  Region: string;
  Groups: { ID: string; Name: string }[];
};
type Plan = {
  CIDR: string;
  Decision: string;
  Ports: string;
  Minutes: number;
  Existing: number;
  Exact: number;
  Overlap: number;
  Unknown: number;
};
function message(error: unknown) {
  switch ((error as Error).message) {
    case "400":
      return "请检查 IP 地址和安全组，输入单个 IPv4 地址。";
    case "401":
      return "管理员登录已过期，请重新登录。";
    case "409":
      return "申请状态已更新，请关闭预览后重新选择。";
    case "503":
      return "只读配置不完整，请检查服务端地域和临时凭据。";
    default:
      return "无法读取安全组，请检查网络、临时凭据有效期及只读权限。";
  }
}
function Review({ resource, grant }: { resource: Resource; grant?: Grant }) {
  const [info, set] = useState<Groups>(),
    [id, select] = useState(""),
    [ip, input] = useState(""),
    [plan, show] = useState<Plan>(),
    [err, warn] = useState(""),
    [retry, reset] = useState(0),
    [loading, wait] = useState(false);
  useEffect(() => {
    let alive = true;
    warn("");
    set(undefined);
    show(undefined);
    select("");
    request("admin/cloud/groups")
      .then((d: Groups) => {
        if (!alive) return;
        set(d);
        const sample = d.Source === "sample";
        input(sample ? "203.0.113.26" : "");
        if (sample || d.Groups.length === 1) select(d.Groups[0]?.ID || "");
      })
      .catch((e) => {
        if (alive) warn(message(e));
      });
    return () => {
      alive = false;
    };
  }, [retry]);
  const sample = info?.Source === "sample";
  const [attempt, run] = useState(0);
  useEffect(() => {
    if (!info || !id || !ip.trim() || (!sample && !attempt)) return;
    let alive = true;
    warn("");
    wait(true);
    request("admin/cloud/preview", {
      Group: id,
      Grant: grant?.ID,
      Resource: grant ? undefined : resource.ID,
      Address: ip.trim(),
    })
      .then((p) => {
        if (alive) show(p);
      })
      .catch((e) => {
        if (alive) warn(message(e));
      })
      .finally(() => {
        if (alive) wait(false);
      });
    return () => {
      alive = false;
    };
  }, [id, ip, info, attempt, sample, resource.ID, grant?.ID]);
  function clear() {
    run(0);
    show(undefined);
    warn("");
    wait(false);
  }
  return (
    <>
      <div className="cloud-title">
        <ShieldCheck />
        <Dialog.Title>入站规则预览</Dialog.Title>
      </div>
      <Dialog.Description>
        {resource.Name} · TCP / {resource.Ports}
        {grant ? " · " + grant.Owner : ""}
      </Dialog.Description>
      {info && (
        <>
          <div className="cloud-mode">
            {sample
              ? "样例安全组 · 未连接云账号"
              : "阿里云 ECS · 只读 · " + info.Region}
          </div>
          {info.Groups.length ? (
            <>
              <label>
                安全组
                <select
                  value={id}
                  onChange={(e) => {
                    clear();
                    select(e.target.value);
                  }}
                >
                  <option value="" disabled>
                    选择安全组
                  </option>
                  {info.Groups.map((g) => (
                    <option key={g.ID} value={g.ID}>
                      {g.Name || "未命名"} · {g.ID}
                    </option>
                  ))}
                </select>
              </label>
              {!sample && (
                <form
                  onSubmit={(e) => {
                    e.preventDefault();
                    run((x) => x + 1);
                  }}
                >
                  <label>
                    用于比对的单个 IP
                    <input
                      required
                      value={ip}
                      maxLength={45}
                      onChange={(e) => {
                        clear();
                        input(e.target.value);
                      }}
                      placeholder="输入 IPv4 地址"
                    />
                  </label>
                  <button
                    className="primary"
                    disabled={!id || !ip.trim() || loading}
                  >
                    检查放行状态 <ArrowRight />
                  </button>
                </form>
              )}
            </>
          ) : (
            <p>该地域没有可读取的安全组。</p>
          )}
        </>
      )}
      {((!info && !err) || loading) && <p>读取中…</p>}
      {plan && (
        <div
          className={"plan " + (plan.Unknown + plan.Overlap ? "attention" : "")}
          aria-live="polite"
        >
          <strong>{plan.Decision}</strong>
          <div className="cidr">
            {plan.CIDR} <ArrowRight size={14} /> TCP / {plan.Ports}
          </div>
          <div>
            {grant ? "申请时长" : "最长授权"}{" "}
            {plan.Minutes < 60
              ? plan.Minutes + " 分钟"
              : plan.Minutes / 60 + " 小时"}{" "}
            · 共 {plan.Existing} 条入站规则
          </div>
          <div>
            相同 {plan.Exact}　重叠 {plan.Overlap}　未判定 {plan.Unknown}
          </div>
        </div>
      )}
      {err && (
        <p role="alert">
          {err}{" "}
          <button onClick={() => reset((n) => n + 1)}>
            <RotateCw size={14} />
            重试
          </button>
        </p>
      )}
      <small>
        只检查安全组是否允许该 IP
        访问所选端口。不会修改规则，也不测试实际连通性。
      </small>
    </>
  );
}
export default function CloudPreview(props: {
  resource: Resource;
  grant?: Grant;
}) {
  return (
    <Dialog.Root>
      <Dialog.Trigger className="preview-link">
        <Eye size={15} />
        预览
      </Dialog.Trigger>
      <Dialog.Portal>
        <Dialog.Overlay className="overlay" />
        <Dialog.Content className="dialog cloud-panel">
          <Dialog.Close className="icon close" aria-label="关闭预览">
            <X />
          </Dialog.Close>
          <Review {...props} />
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  );
}
