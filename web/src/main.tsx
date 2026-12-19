import Connection from "./connection";
import Passes from "./passes";

import CloudPreview from "./cloud";
import MemberGate from "./member";
import Portal, { AdminGate, request } from "./portal";
import React, { useState, useEffect } from "react";
import { createRoot } from "react-dom/client";
import * as Dialog from "@radix-ui/react-dialog";
import {
  Ticket,
  Layers,
  ScrollText,
  Cloud,
  Menu,
  ChevronRight,
  UserRoundCog,
  Plus,
  X,
  Server,
} from "lucide-react";
import "./style.css";
export type Resource = {
  ID: number;
  Name: string;
  Region: string;
  Kind: string;
  Ports: string;
  Limit: number;
  Review: boolean;
};
export type Grant = {
  ID: number;
  Resource: number;
  Owner: string;
  Minutes: number;
  Phase: string;
  CIDR: string;
  Status: string;
  Reason: string;
  Created: number;
  Expires: number;
};
export type State = {
  Remote: boolean;
  Live: boolean;

  IP: string;
  Now: number;
  Resources: Resource[];
  Grants: Grant[];
  Events: {
    ID: number;
    At: number;
    Actor: string;
    Action: string;
    Name: string;
  }[];
};
const titles = ["通行证", "资源管理", "阿里云连接", "审计日志"];
const icons = [Ticket, Layers, Cloud, ScrollText];
function App() {
  const [page, go] = useState(0),
    [menu, toggle] = useState(false),
    [data, set] = useState<State>(),
    [failure, fail] = useState(false),
    [modal, show] = useState(false),
    [err, warn] = useState(""),
    [busy, lock] = useState(false),
    [query, search] = useState("");
  async function refresh() {
    try {
      set(await request("admin/state"));
      fail(false);
    } catch (e) {
      if ((e as Error).message === "401") location.reload();
      fail(true);
    }
  }
  useEffect(() => {
    void refresh();
    const t = setInterval(refresh, 4000);
    return () => clearInterval(t);
  }, []);
  async function removeResource(r: Resource) {
    if (
      !confirm(
        "删除「" +
          r.Name +
          "」？关联通行证将全部吊销，FriGate 添加的白名单将进入回收流程。",
      )
    )
      return;
    lock(true);
    try {
      set(
        await request("admin/change", { Action: "delete", Item: { ID: r.ID } }),
      );
    } catch {
      alert("删除未完成，请刷新后重试。");
    } finally {
      lock(false);
    }
  }
  async function create(f: HTMLFormElement) {
    const fields = new FormData(f);
    const Ports = String(fields.get("port"));
    if (
      Ports.split(/[,，]/).length > 32 ||
      Ports.split(/[,，]/).some((x) => {
        const m = x.trim().match(/^(\d{1,5})(?:\s*-\s*(\d{1,5}))?$/);
        if (!m) return true;
        const lo = Number(m[1]),
          hi = Number(m[2] ?? m[1]);
        return lo < 1 || lo > hi || hi > 65535;
      })
    ) {
      warn("端口须在 1–65535，范围从小到大，最多 32 组。");
      return;
    }
    lock(true);
    try {
      set(
        await request("admin/change", {
          Action: "create",
          Item: { Name: fields.get("name"), Ports },
        }),
      );
      show(false);
      search("");
    } catch {
      warn("保存失败，请检查名称是否重复。");
    } finally {
      lock(false);
    }
  }
  if (!data)
    return (
      <div className="loading">
        {failure ? "连接中断，正在重试" : "正在加载…"}
      </div>
    );
  return (
    <>
      <aside className={menu ? "visible" : ""}>
        <div className="logo">
          <svg width="34" height="36" viewBox="0 0 34 36">
            <path
              d="M3 31V8L18 1 32 8V29L24 33V13L18 10 11 13V34Z"
              fill="#ff6b30"
            />
            <path d="M14 15 21 12V31L14 35Z" fill="#172a47" />
          </svg>
          FriGate
        </div>

        <small className="group">管理空间</small>
        {titles.map((t, i) => {
          const I = icons[i];
          return (
            <button
              key={t}
              className={"nav " + (page === i ? "chosen" : "")}
              onClick={() => {
                go(i);
                toggle(false);
                search("");
              }}
            >
              <I />
              {t}
            </button>
          );
        })}
        <div className="bottom">
          <div className="version">
            <i />
            {failure ? "服务重连中" : "服务运行中"}
            <span>v1.0.0</span>
          </div>
        </div>
      </aside>
      {menu && <div className="veil" onClick={() => toggle(false)} />}
      <main>
        <header>
          <button
            className="icon mobile"
            aria-label="菜单"
            onClick={() => toggle(true)}
          >
            <Menu />
          </button>
          <span className="crumb">
            管理空间
            <ChevronRight size={14} />
          </span>
          {titles[page]}
          <div className="grow" />
          <button
            className="person"
            onClick={async () => {
              await request("session", { Action: "logout" });
              location.reload();
            }}
          >
            <b>管</b>退出登录
            <UserRoundCog size={16} />
          </button>
        </header>
        <section>
          {page === 0 ? (
            data.Resources.length ? (
              <Passes resources={data.Resources} />
            ) : (
              <div className="tickets">
                <div className="heading">
                  <h1>通行证</h1>
                </div>
                <div className="box issue">
                  <strong>先添加一个资源，即可签发通行证。</strong>
                  <button
                    className="primary"
                    onClick={() => {
                      go(1);
                      show(true);
                    }}
                  >
                    添加资源
                  </button>
                </div>
              </div>
            )
          ) : page === 2 ? (
            <Connection />
          ) : (
            <>
              <div className="heading">
                <h1>{titles[page]}</h1>
                <div className="grow" />
                {page === 1 && (
                  <button
                    className="primary"
                    onClick={() => {
                      show(true);
                      warn("");
                    }}
                  >
                    <Plus size={17} />
                    添加资源
                  </button>
                )}
              </div>
              <div className="box">
                <div className="bar">
                  <strong>{page === 1 ? "全部资源" : "最近 200 条操作"}</strong>
                  <div className="grow" />
                  <label className="search">
                    <input
                      placeholder="搜索"
                      value={query}
                      onChange={(e) => search(e.target.value)}
                    />
                  </label>
                </div>
                <div className="scroll">
                  <table>
                    <thead>
                      <tr>
                        {(page === 1
                          ? ["资源名称", "TCP 端口范围", "操作"]
                          : ["时间", "操作人", "操作", "资源名称"]
                        ).map((h) => (
                          <th key={h}>{h}</th>
                        ))}
                      </tr>
                    </thead>
                    <tbody>
                      {page === 1
                        ? data.Resources.filter((r) =>
                            (r.Name + r.Ports).includes(query),
                          ).map((r) => (
                            <tr key={r.ID}>
                              <td>
                                <div className="item">
                                  <div className="type">
                                    <Server size={18} />
                                  </div>
                                  <strong>{r.Name}</strong>
                                </div>
                              </td>
                              <td className="mono">{r.Ports}</td>
                              <td>
                                <CloudPreview resource={r} />
                                <button
                                  style={{ color: "#ad3828", marginLeft: 18 }}
                                  disabled={busy}
                                  onClick={() => removeResource(r)}
                                >
                                  删除
                                </button>
                              </td>
                            </tr>
                          ))
                        : data.Events.filter((e) =>
                            (e.Actor + e.Action + e.Name).includes(query),
                          ).map((e) => (
                            <tr key={e.ID}>
                              <td>
                                {new Date(e.At * 1000).toLocaleString("zh-CN")}
                              </td>
                              <td>{e.Actor}</td>
                              <td
                                style={{
                                  whiteSpace: "normal",
                                  overflowWrap: "anywhere",
                                }}
                              >
                                {e.Action}
                              </td>
                              <td>{e.Name}</td>
                            </tr>
                          ))}
                    </tbody>
                  </table>
                </div>
              </div>
            </>
          )}
        </section>
      </main>
      <Dialog.Root open={modal} onOpenChange={show}>
        <Dialog.Portal>
          <Dialog.Overlay className="overlay" />
          <Dialog.Content className="dialog" aria-describedby={undefined}>
            <Dialog.Title>添加资源</Dialog.Title>
            <Dialog.Close className="icon close" aria-label="关闭">
              <X />
            </Dialog.Close>
            <form
              onSubmit={(e) => {
                e.preventDefault();
                void create(e.currentTarget);
              }}
            >
              <label>
                资源名称
                <input
                  name="name"
                  required
                  maxLength={30}
                  placeholder="开发环境"
                />
              </label>
              <label>
                TCP 端口范围
                <input
                  name="port"
                  required
                  maxLength={450}
                  onChange={() => warn("")}
                  placeholder="22, 3000-3010, 8080"
                />
              </label>
              <p>多个端口用逗号分隔，连续范围用短横线连接。</p>
              {err && <p role="alert">{err}</p>}
              <button className="primary" disabled={busy}>
                保存资源
              </button>
            </form>
          </Dialog.Content>
        </Dialog.Portal>
      </Dialog.Root>
    </>
  );
}
createRoot(document.getElementById("root")!).render(
  location.pathname.endsWith("/admin") ? (
    <AdminGate>
      <App />
    </AdminGate>
  ) : (
    <MemberGate>{(member) => <Portal member={member} />}</MemberGate>
  ),
);
