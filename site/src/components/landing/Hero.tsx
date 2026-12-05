import { useState } from 'react';
import { Check, Copy, Download, Github, Monitor, Moon, Server, Sun, Terminal, Tag } from 'lucide-react';

const repository = 'https://github.com/UnbalancedCat/ipgw-meta';
const products = [
  { name: '桌面 GUI（推荐）', icon: Monitor, commands: [
    'irm https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/main/install-ui.ps1 | iex',
    'curl -fsSL https://raw.githubusercontent.com/UnbalancedCat/ipgw-meta/main/install-ui.sh | bash',
  ] },
  { name: 'NAS / Docker', icon: Server, commands: ['docker compose up -d'] },
  { name: '命令行 CLI', icon: Terminal, commands: [
    'irm https://github.com/UnbalancedCat/ipgw-meta/releases/latest/download/install.ps1 | iex',
    'curl -fsSL https://github.com/UnbalancedCat/ipgw-meta/releases/latest/download/install.sh | bash',
  ] },
];

function Command({ value }: { value: string }) {
  const [feedback, setFeedback] = useState('');
  async function copy() {
    try {
      await navigator.clipboard.writeText(value);
      setFeedback('已复制');
    } catch {
      setFeedback('请手动复制');
    }
  }
  return <div className="command">
    <Terminal size={17} aria-hidden="true" /><code>{value}</code>
    <button type="button" onClick={copy} aria-live="polite" data-copied={feedback === '已复制'}>
      {feedback === '已复制' ? <Check size={15}/> : <Copy size={15}/>}
      {feedback || '复制'}
    </button>
  </div>;
}

export default function Hero() {
  const [product, choose] = useState(0);
  const [platform, setPlatform] = useState(0);
  const commands = products[product].commands;
  const command = commands[platform] ?? commands[0];
  return <section className="landing-hero" aria-labelledby="landing-title">
    <button className="theme-toggle" type="button" aria-label="切换明暗主题" title="切换明暗主题" onClick={() => {
      const picker = document.querySelector<HTMLSelectElement>('starlight-theme-select select');
      if (picker) {
        picker.value = document.documentElement.dataset.theme === 'dark' ? 'light' : 'dark';
        picker.dispatchEvent(new Event('change', { bubbles: true }));
      }
    }}><Sun size={17}/><Moon size={17}/></button>
    <a className="release" href="/changelog/"><Tag size={14}/> 桌面端 ui-v0.1.5-beta · CLI v1.7.1</a>
    <h1 id="landing-title">东北大学校园网，<br/>从桌面托盘连接。</h1>
    <p className="lead">桌面 GUI、NAS WebUI 与 Docker、命令行 CLI 和 Go SDK，<br className="wide-break"/>共用一套 HTTPS 认证内核。</p>
    <div className="actions">
      <a className="primary" href="#install" onClick={() => choose(0)}><Download size={16}/>立即安装桌面端</a>
      <a className="secondary" href="/getting-started/desktop-gui/">浏览使用文档</a>
      <a href={repository}><Github size={16}/>GitHub</a>
    </div>
    <div id="install" className="installer" tabIndex={-1}>
      <div className="products" role="group" aria-label="安装目标">
        {products.map(({name, icon: Icon}, i) =>
          <button type="button" key={name} aria-pressed={i === product} onClick={() => choose(i)}><Icon size={16}/>{name}</button>
        )}
      </div>
      <div className="install-body">
        {commands.length > 1 ? <div className="platforms" role="group" aria-label="操作系统">
          {['Windows PowerShell', 'Linux & macOS'].map((name, i) =>
            <button type="button" key={name} aria-pressed={i === platform} onClick={() => setPlatform(i)}>{name}</button>
          )}
        </div> : <p className="docker-note">在仓库根目录复制 .env.example 为 .env，设置强随机 IPGW_WEB_TOKEN 后启动。 <a href="/getting-started/web-docker/">部署指南</a></p>}
        <Command key={command} value={command}/>
        <div className="downloads"><a href={repository + '/releases'}>GitHub Releases</a><span aria-hidden="true">·</span><a href="/faq/">离线安装</a></div>
      </div>
    </div>
  </section>;
}
