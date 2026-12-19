import { useEffect, useState } from "react";
import { request } from "./portal";
export type Status = {
  PersistentAK: boolean;
  Group: string;
  Outstanding: number;
  Mode: string;
  Region: string;
  Source: string;
  HasEnv: boolean;
};
const methods: Record<string, string> = {
  sample: "离线示例",
  ak: "AccessKey",
  role: "ECS 实例 RAM 角色",
  sts: "临时 STS 凭据",
  env: "启动环境变量",
};
export default function Connection() {
  const [groups, options] = useState<{ ID: string; Name: string }[]>([]);
  const [status, set] = useState<Status>(),
    [mode, select] = useState("role"),
    [busy, lock] = useState(false),
    [err, warn] = useState(""),
    [msg, notify] = useState("");
  async function load() {
    const s: Status = await request("admin/cloud/connection");
    set(s);
    select(s.Mode === "sample" ? "ak" : s.Mode);
    options([]);
    if (s.Source === "readonly")
      options((await request("admin/cloud/groups")).Groups);
  }
  useEffect(() => {
    load().catch(() => warn("无法读取连接状态，请刷新后重试。"));
  }, []);
  async function save(form: HTMLFormElement, Mode: string) {
    const data = Object.fromEntries(new FormData(form));
    lock(true);
    warn("");
    notify("");
    try {
      await request(
        "admin/cloud/connection",
        Mode === "sample" ? { Mode } : { Mode, ...data },
      );
      form.reset();
      await load();
      notify(
        Mode === "sample" ? "已切换到离线示例。" : "已刷新当前地域的安全组。",
      );
    } catch (e) {
      warn(
        (e as Error).message === "401"
          ? "请重新登录管理员。"
          : "未能确认连接，请检查地域、连接凭据或实例角色及读取权限，刷新核对当前状态。",
      );
    } finally {
      lock(false);
    }
  }
  return (
    <div className="tickets">
      <div className="heading">
        <h1>阿里云连接</h1>
      </div>
      {status?.Source === "readonly" && (
        <form
          className="box issue connection"
          style={{ marginBottom: 18 }}
          onSubmit={async (e) => {
            e.preventDefault();
            const Group = new FormData(e.currentTarget).get("group");
            lock(true);
            try {
              await request("admin/cloud/target", {
                Group,
                Region: status.Region,
              });
              await load();
              notify("已启用真实放行，仅对新签发的通行证生效。");
              warn("");
            } catch {
              warn("安全组验证失败，请检查读取权限。");
            } finally {
              lock(false);
            }
          }}
        >
          <label>
            {status.Region} · 安全组（{groups.length}）
            <select
              key={status.Group + groups.length}
              name="group"
              required
              defaultValue={
                status.Group || (groups.length === 1 ? groups[0].ID : "")
              }
            >
              <option value="">
                {groups.length
                  ? "选择安全组"
                  : "当前地域未查到安全组，请切换地域"}
              </option>
              {groups.map((g) => (
                <option key={g.ID} value={g.ID}>
                  {g.Name} · {g.ID}
                </option>
              ))}
            </select>
          </label>
          <p>
            {status.Group
              ? "已启用。新通行证将绑定所选安全组。"
              : "启用后，新通行证用户点击放行会写入真实入站规则。"}
          </p>
          <button className="primary" disabled={busy || !groups.length}>
            启用真实放行
          </button>
        </form>
      )}
      {status && (
        <form
          className="box issue connection"
          autoComplete="off"
          onSubmit={(e) => {
            e.preventDefault();
            void save(e.currentTarget, mode);
          }}
        >
          <strong>
            当前 ·{" "}
            {status.Source === "unavailable"
              ? "配置不可用"
              : status.Source === "sample"
                ? "离线示例"
                : methods[status.Mode] + " · " + status.Region + " · 已连接"}
          </strong>
          <label>
            连接方式
            <select
              disabled={busy}
              value={mode}
              onChange={(e) => {
                select(e.target.value);
                notify("");
                warn("");
              }}
            >
              <option value="ak">AccessKey</option>
              <option value="role">ECS 实例 RAM 角色（推荐）</option>
              <option value="sts">临时 STS 凭据</option>
              {status.HasEnv && <option value="env">启动环境变量</option>}
            </select>
          </label>
          {mode !== "env" && (
            <label>
              地域 ID
              <input
                list="regions"
                required
                name="Region"
                placeholder="cn-hangzhou"
                defaultValue={
                  status.Source === "readonly" ? status.Region : "cn-hangzhou"
                }
                pattern="[a-z]{2,4}-[a-z0-9\-]{2,36}"
              />
              <datalist id="regions">
                {Object.entries({
                  "cn-beijing": "北京",
                  "cn-hangzhou": "杭州",
                  "cn-shanghai": "上海",
                  "cn-shenzhen": "深圳",
                  "cn-hongkong": "香港",
                  "cn-qingdao": "青岛",
                  "cn-guangzhou": "广州",
                  "cn-chengdu": "成都",
                  "ap-southeast-1": "新加坡",
                }).map(([k, v]) => (
                  <option key={k} value={k}>
                    {v}
                  </option>
                ))}
              </datalist>
            </label>
          )}
          {mode === "role" ? (
            <p>
              在控制台给实例绑定 RAM
              角色，FriGate 自动获取并刷新临时凭据，只保存地域和连接方式。
            </p>
          ) : mode === "sts" || mode === "ak" ? (
            <>
              <p>
                {mode === "ak"
                  ? status.PersistentAK
                    ? "使用仅限测试安全组的 RAM 用户。密钥加密保存，不会回显。"
                    : "使用 RAM 用户的密钥，仅保留在内存中。重启后需重新连接。"
                  : "临时凭据仅驻留内存，过期后请重新填写。"}
              </p>
              {[
                ["ID", "AccessKey ID"],
                ["Secret", "AccessKey Secret"],
                ...(mode === "sts" ? [["Token", "Security Token"]] : []),
              ].map(([name, title]) => (
                <label key={name}>
                  {title}
                  <input
                    required={
                      !(
                        mode === "ak" &&
                        status.Mode === "ak" &&
                        status.PersistentAK
                      )
                    }
                    placeholder={
                      mode === "ak" &&
                      status.Mode === "ak" &&
                      status.PersistentAK
                        ? "留空沿用已保存的密钥"
                        : ""
                    }
                    type="password"
                    name={name}
                    autoComplete="new-password"
                  />
                </label>
              ))}
            </>
          ) : (
            <p>使用启动时配置的地域和临时凭据。</p>
          )}
          <p>
            需要
            ecs:DescribeSecurityGroups、ecs:DescribeSecurityGroupAttribute、ecs:AuthorizeSecurityGroup
            和 ecs:RevokeSecurityGroup。连接测试只检查读取权限。
          </p>
          <div>
            <button className="primary" disabled={busy}>
              {busy ? "正在验证…" : "连接并查询安全组"}
            </button>
            {status.Mode !== "sample" && (
              <button
                className="outline"
                type="button"
                disabled={busy}
                onClick={(e) => void save(e.currentTarget.form!, "sample")}
              >
                断开连接
              </button>
            )}
          </div>
        </form>
      )}
      {status?.Outstanding ? (
        <p role="alert">
          还有 {status.Outstanding}{" "}
          项云端授权或回收任务。请保持服务运行和凭据有效，完成回收后再断开连接。
        </p>
      ) : null}
      {err && <p role="alert">{err}</p>}
      {msg && <p role="status">{msg}</p>}
    </div>
  );
}
