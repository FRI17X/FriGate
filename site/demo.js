const el = id => document.getElementById(id)
const repo = 'https://github.com/FRI17X/FriGate'
const version = '1.1.1'
const files = repo + '/releases/download/v' + version + '/'
const translations = [...document.querySelectorAll('[data-zh]')].map(node => [node, node.textContent])
const words = (en, cn) => zh ? cn : en
const url = new URL(location.href)
let preference = url.searchParams.get('lang')
try {
  if (!['zh', 'en'].includes(preference)) preference = localStorage.getItem('fg:lang')
} catch {}
let zh = preference === 'zh'
let mode = 'binary'
let step = 0
let revert
const platform = navigator.platform || ''
if (/Win/.test(platform)) el('os').value = 'windows-amd64'
if (/Mac/.test(platform)) el('os').value = 'darwin-arm64'
if (/Linux.*(aarch64|arm64)/i.test(platform)) el('os').value = 'linux-arm64'

function renderDemo() {
  const states = [
    ['Office · Example IP','办公室 · 示例 IP','Until 18:00','18:00 到期','Switch to home Wi-Fi →','切换到家庭网络 →','10:00 · Access granted for 8 hours. This simulation uses example addresses only.','10:00 · 已授权 8 小时。演示只用示例地址，不读取你的 IP。'],
    ['Home · Example IP','家中 · 示例 IP','Pending','待更新','Update my IP →','更新当前 IP →','14:00 · You switched networks. The office rule is still active. Your home IP needs access.','14:00 · 已换网。办公室 IP 仍在白名单中，家庭 IP 尚未放行。'],
    ['Home · Example IP','家中 · 示例 IP','Until 18:00','18:00 到期','Skip to 18:00 →','快进至 18:00 →','14:00 · Office rule removed. Your home IP is allowed for the remaining 4 hours.','14:00 · 旧规则已回收，新 IP 已放行。授权还剩 4 小时。'],
    ['Home · Example IP','家中 · 示例 IP','Expired','已回收','Replay demo ↻','重新体验 ↻','18:00 · Temporary rule removed. Pre-existing rules are unchanged.','18:00 · 临时规则已移除，原有规则保持不变。']
  ]
  const open = step % 2 === 0
  document.querySelector('.demo').dataset.state = open ? 'active' : 'expired'
  document.querySelector('.label b').textContent = '0' + (step + 1) + ' / 04'
  el('symbol').setAttribute('d', open ? 'M-13 -3L-4 6L14 -12' : 'M-11 -13L11 9M11 -13L-11 9')
  el('ip').textContent = step ? '203.0.113.26' : '192.0.2.17'
  ;['network','expiry','step','message'].forEach((id,i) => {
    el(id).textContent = states[step][i * 2 + Number(zh)]
  })
}

function renderInstall() {
  clearTimeout(revert)
  const binary = mode === 'binary'
  const os = el('os').value
  const win = binary && os.startsWith('windows')
  const docker = mode === 'docker'
  const base = 'FriGate-v' + version + '-' + (docker ? 'docker-amd64' : os)
  const archive = base + (win ? '.zip' : '.tar.gz')
  el('platform').hidden = !binary
  el('sum').hidden = mode === 'source'
  el('method').textContent = binary ? words('Recommended · v','推荐 · v')+version :
    docker ? words('Prebuilt image · Linux x86-64','预构建镜像 · Linux x86-64') : words('Build from source','从源码构建')
  el('hint').textContent = binary ?
    words('Choose your platform. Verify the checksum, then run these commands in the download folder. No Docker required.','选择运行平台，核对校验值后，在下载目录执行命令。无需安装 Docker。') :
    docker ? words('Verify the archive, then load it directly. The named volume keeps your data. Container egress may differ from your host.','校验后直接导入压缩包，数据保留在命名卷。容器公网出口可能与宿主机不同。') :
    words('Requires Git, Go 1.24+, Node.js 22.12+ and pnpm 10. Build the embedded web interface first.','需要 Git、Go 1.24+、Node.js 22.12+ 和 pnpm 10。先构建内嵌网页。')
  el('download').href = mode === 'source' ? repo + '/tree/v' + version : files + archive
  el('download').textContent = mode === 'source' ? words('View code ↗','查看代码 ↗') : docker ? words('Get image ↓','下载镜像 ↓') : words('Download ↓','下载程序 ↓')
  el('shell').textContent = win ? 'POWERSHELL' : docker ? 'DOCKER' : 'TERMINAL'
  const commands = binary ?
    (win ? ['Expand-Archive -Path .\\'+archive+' -DestinationPath .','cd '+base,'.\\frigate.exe'] : ['tar -xzf '+archive,'cd '+base,'./frigate']) :
    docker ? ['docker load -i '+archive,'docker run --rm -p 127.0.0.1:17817:17817 -v frigate-demo:/app/data fri17x/frigate:'+version] :
    ['git clone --branch v'+version+' --depth 1 '+repo+'.git','cd FriGate','(cd web && pnpm install --frozen-lockfile && pnpm build)','go test ./...','go build -trimpath -o frigate .','./frigate']
  el('commands').textContent = commands.join('\n')
  el('copy').textContent = words('Copy','复制')
  document.querySelectorAll('[data-mode]').forEach(button => button.setAttribute('aria-pressed', String(mode === button.dataset.mode)))
}
function render() {
  document.documentElement.lang = zh ? 'zh-CN' : 'en'
  document.title = words('FriGate — Self-service IP allowlisting for Alibaba Cloud ECS','FriGate — 阿里云安全组自助 IP 白名单')
  translations.forEach(([node,en]) => { node.textContent = words(en,node.dataset.zh) })
  el('lang').textContent = words('中文','English')
  el('lang').lang = zh ? 'en' : 'zh-CN'
  document.querySelector('.modes').setAttribute('aria-label', words('Installation','安装方式'))
  el('guide').href = repo + '/blob/main/QUICKSTART' + (zh ? '.zh-CN' : '') + '.md'
  renderDemo()
  renderInstall()
}
el('lang').onclick = () => {
  zh = !zh
  const lang = zh ? 'zh' : 'en'
  try { localStorage.setItem('fg:lang',lang) } catch {}
  const current = new URL(location.href)
  current.searchParams.set('lang',lang)
  try { history.replaceState(null,'',current) } catch {}
  render()
}
el('step').onclick = () => { step = (step + 1) % 4; renderDemo() }
el('os').onchange = renderInstall
document.querySelectorAll('[data-mode]').forEach(button => {
  button.onclick = () => { mode = button.dataset.mode; renderInstall() }
})
el('copy').onclick = async () => {
  try {
    await navigator.clipboard.writeText(el('commands').textContent)
    el('copy').textContent = words('Copied','已复制')
  } catch {
    const range = document.createRange()
    range.selectNodeContents(el('commands'))
    const selection = window.getSelection()
    selection.removeAllRanges()
    selection.addRange(range)
    el('copy').textContent = words('Select & copy','请手动复制')
  }
  clearTimeout(revert)
  revert = setTimeout(() => { el('copy').textContent = words('Copy','复制') }, 2200)
}
render()
