const byId = id => document.getElementById(id)
const stages = [
  ['办公室 · 示例 IP', '192.0.2.17', '18:00 到期', '模拟切换到家庭网络　→', '10:00 已授权 8 小时。演示不读取你的 IP，也不连接云账号。'],
  ['家中 · 示例 IP', '203.0.113.26', '待更新', '更新当前 IP　→', '14:00 切换网络。旧 IP 仍在白名单中，新 IP 尚未放行。'],
  ['家中 · 示例 IP', '203.0.113.26', '18:00 到期', '快进至 18:00　→', '14:00 旧规则已回收，新 IP 已放行。授权还剩 4 小时。'],
  ['家中 · 示例 IP', '203.0.113.26', '已回收', '重新体验　↻', '18:00 临时规则已移除。原有安全组规则保持不变。']
]
let step = 0
byId('step').onclick = () => {
  step = (step + 1) % stages.length
  const open = step % 2 === 0
  document.querySelector('.demo').dataset.state = open ? 'active' : 'expired'
  byId('symbol').setAttribute('d', open ? 'M-13 -3L-4 6L14 -12' : 'M-11 -13L11 9M11 -13L-11 9')
  ;['network','ip','expiry','step','message'].forEach((id,i) => {
    byId(id).textContent = stages[step][i]
  })
}
byId('copy').onclick = async () => {
  try {
    await navigator.clipboard.writeText(byId('commands').textContent)
    byId('copy').textContent = '已复制'
  } catch {
    const range = document.createRange()
    range.selectNodeContents(byId('commands'))
    const selection = window.getSelection()
    selection.removeAllRanges()
    selection.addRange(range)
    byId('copy').textContent = '请手动复制'
  }
}
