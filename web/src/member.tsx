import { useEffect, useState } from "react";
import { ArrowRight, KeyRound } from "lucide-react";
import { Logo, request } from "./portal";

async function deviceKey(create: boolean) {
  const db = await new Promise<IDBDatabase>((resolve, reject) => {
    const req = indexedDB.open("frigate-device", 1);
    req.onupgradeneeded = () => req.result.createObjectStore("device");
    req.onerror = () => reject(req.error);
    req.onsuccess = () => resolve(req.result);
  });
  try {
    const fresh = create
      ? await crypto.subtle.generateKey(
          { name: "ECDSA", namedCurve: "P-256" },
          false,
          ["sign", "verify"],
        )
      : undefined;
    return await new Promise<CryptoKeyPair | undefined>((resolve, reject) => {
      const tx = db.transaction("device", fresh ? "readwrite" : "readonly");
      const store = tx.objectStore("device");
      const get = store.get("pair");
      get.onsuccess = () => {
        if (!get.result && fresh) store.put(fresh, "pair");
      };
      tx.onabort = () => reject(tx.error);
      tx.oncomplete = () => resolve(get.result || fresh);
    });
  } finally {
    db.close();
  }
}
function encode(bytes: ArrayBuffer) {
  return btoa(String.fromCharCode(...new Uint8Array(bytes)));
}
export default function MemberGate({
  children,
}: {
  children: (name: string) => React.ReactNode;
}) {
  const [member, setMember] = useState(""),
    [busy, lock] = useState(true),
    [paused, setPaused] = useState(false),
    [err, warn] = useState("");
  async function enter(Code = "") {
    lock(true);
    warn("");
    try {
      if (!crypto.subtle || !window.indexedDB) {
        warn("请在支持本地存储的浏览器中通过 HTTPS 或本机地址打开。");
        return;
      }
      const pair = await deviceKey(!!Code);
      if (!pair) return;
      const Public = encode(
        await crypto.subtle.exportKey("raw", pair.publicKey),
      );
      const { nonce } = await request("device/challenge", { Public, Code });
      const Signature = encode(
        await crypto.subtle.sign(
          { name: "ECDSA", hash: "SHA-256" },
          pair.privateKey,
          new TextEncoder().encode(nonce),
        ),
      );
      const { owner } = await request("device/verify", {
        Nonce: nonce,
        Signature,
      });
      setPaused(false);

      setMember(owner);
    } catch (e) {
      if (!Code && e instanceof Error && e.message === "423") {
        setPaused(true);
        return;
      }
      if (e instanceof Error && e.message === "401") setPaused(false);
      warn(
        e instanceof Error && e.message === "401"
          ? Code
            ? "邀请码无效、已使用或已过期，请联系管理员。"
            : "此浏览器尚未绑定或通行证已失效，请联系管理员。"
          : "验证失败，请检查网络与浏览器存储权限后刷新。",
      );
    } finally {
      lock(false);
    }
  }
  useEffect(() => {
    void enter();
  }, []);
  useEffect(() => {
    if (!paused || busy || member) return;
    const retry = () => {
      if (!document.hidden) void enter();
    };
    const timer = setTimeout(retry, 5000);
    document.addEventListener("visibilitychange", retry);
    return () => {
      clearTimeout(timer);
      document.removeEventListener("visibilitychange", retry);
    };
  }, [paused, busy, member]);
  if (member) return children(member);
  return (
    <div className="portal harbor">
      <div className="boarding">
        <div className="river">
          <Logo />
          <svg
            viewBox="0 0 440 240"
            preserveAspectRatio="xMidYMax slice"
            aria-hidden="true"
          >
            <defs>
              <linearGradient id="haze" x2="0" y2="1">
                <stop stopColor="#101f42" />
                <stop offset=".67" stopColor="#d99983" />
                <stop offset="1" stopColor="#364e7d" />
              </linearGradient>
              <radialGradient id="sunrise">
                <stop stopColor="#ffbc7d" />
                <stop offset="1" stopColor="#ff9048" stopOpacity="0" />
              </radialGradient>
            </defs>
            <rect width="440" height="240" fill="url(#haze)" />
            <circle cx="278" cy="126" r="90" fill="url(#sunrise)" />
            <circle cx="278" cy="126" r="23" fill="#ffecbd" />
            <path
              d="M0 120L40 100 85 122 100 119 161 155 211 137 235 151 257 145 293 158 367 116 410 136 440 110V172H0Z"
              fill="#716883"
              opacity=".55"
            />
            <path
              d="M0 150L57 120 115 158 144 145 212 170H302L349 145 372 148 440 95V175H0Z"
              fill="#4a547e"
            />
            <path
              d="M0 108Q54 123 96 148L117 146 190 180H0ZM440 123L390 145 371 142 321 177H440Z"
              fill="#3b5371"
            />
            <path
              d="M0 144L50 156 80 169 114 172 161 192H0ZM440 150L388 163 360 181 324 185 440 191Z"
              fill="#1c3656"
            />
            {Array.from({ length: 16 }, (_, i) => (
              <path
                key={i}
                d={
                  "M" +
                  (265 + Math.sin(i * 5) * 10 - i) +
                  " " +
                  (177 + i * 4) +
                  "h" +
                  (22 + i * 2 + Math.cos(i * 5) * 14)
                }
                stroke="#fff4ce"
                strokeWidth="2"
                opacity={1 - i / 21}
              />
            ))}
            <g fill="#233e58">
              <path d="M180 204Q210 209 236 202L228 211H190Z" />
              <path d="M205 202V164L187 200Z" fill="#f86428" />
              <path d="M207 166V202L224 200Z" fill="#fff8ec" />
            </g>
            <g fill="#fffbeb">
              {Array.from({ length: 56 }, (_, i) => (
                <circle
                  key={i}
                  cx={(i * 121.51) % 440}
                  cy={(i * 57.2) % 105}
                  r={i % 9 === 0 ? 1.1 : 0.6}
                  opacity={0.35 + (i % 6) * 0.11}
                />
              ))}
            </g>
            <path
              d="M101 120 Q220 18 358 44"
              stroke="#ffebd1"
              strokeWidth=".8"
              fill="none"
              opacity=".55"
              strokeDasharray="2 5"
            />
            <path
              d="M352 29L355 41L367 44L355 47L352 59L349 47L337 44L349 41Z"
              fill="#fff3cb"
            />
            <path d="M159 81l33 -31 -29 34z" fill="#fff4d7" opacity=".58" />
          </svg>
        </div>
        <form
          onSubmit={(e) => {
            e.preventDefault();
            const code = String(
              new FormData(e.currentTarget).get("code"),
            ).trim();
            if (code) void enter(code);
          }}
        >
          {paused ? (
            <>
              <h1>通行证已暂停</h1>
              <p>
                浏览器仍已绑定。管理员恢复后，本页会自动进入，无需再次输入邀请码。
              </p>
              {err && <p role="alert">暂时无法连接，正在重试。</p>}
            </>
          ) : (
            <>
              <h1>绑定此浏览器</h1>
              <p>请使用常用浏览器绑定，下次打开会自动验证。</p>
              <label>
                一次性邀请码
                <div>
                  <KeyRound />
                  <input
                    name="code"
                    required
                    autoComplete="off"
                    autoCapitalize="none"
                    spellCheck={false}
                    placeholder="粘贴管理员发来的邀请码"
                  />
                </div>
              </label>
              {err && <p role="alert">{err}</p>}
              <button className="cta" disabled={busy}>
                {busy ? "验证中…" : "绑定并进入"}
                <ArrowRight size={17} />
              </button>
            </>
          )}
        </form>
      </div>
    </div>
  );
}
export function IPCheck() {
  const [ip, set] = useState("");
  return (
    <details className="ipcheck">
      <summary>查看真实出口 IP</summary>
      <p>
        点击查询将访问 ipify。结果仅在本页显示，可能是代理地址，不用于授权。
      </p>
      {ip && <strong>{ip}</strong>}
      <button
        disabled={ip === "查询中…"}
        onClick={async () => {
          set("查询中…");
          try {
            const r = await fetch("https://api64.ipify.org?format=json", {
              referrerPolicy: "no-referrer",
              credentials: "omit",
              signal: AbortSignal.timeout(7000),
            });
            const result = await r.json();
            if (
              !r.ok ||
              typeof result.ip !== "string" ||
              !/^[:.0-9a-f]{3,45}$/i.test(result.ip)
            )
              throw Error();
            set(result.ip);
          } catch {
            set("查询失败，请稍后再试");
          }
        }}
      >
        查询出口 IP
      </button>
    </details>
  );
}
