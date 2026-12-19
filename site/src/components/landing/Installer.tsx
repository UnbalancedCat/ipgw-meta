import { useState } from 'react';
import { ArrowUpRight, Check, ChevronRight, Container, Copy, Download, Monitor, Server, Terminal } from 'lucide-react';
import { cliVersion, repository, uiVersion } from '../../releases';

const platforms = [
  ['Windows', 'x64', 'windows-amd64', 'zip'],
  ['Windows', 'ARM64', 'windows-arm64', 'zip'],
  ['macOS', 'Apple Silicon', 'darwin-arm64', 'tar.gz'],
  ['macOS', 'Intel', 'darwin-amd64', 'tar.gz'],
  ['Linux', 'x64', 'linux-amd64', 'tar.gz'],
  ['Linux', 'ARM64', 'linux-arm64', 'tar.gz'],
];
const products = [
  { name: '桌面客户端', icon: Monitor, binary: 'ipgw-gui', platforms: [0, 2, 4], guide: 'desktop-gui',
    note: 'Windows 需要 WebView2。Debian / Ubuntu 建议选择 .deb 安装包。' },
  { name: '独立 WebUI', icon: Server, binary: 'ipgw-web', platforms: [0, 2, 4, 5], guide: 'web-docker',
    note: '在服务器上运行，通过浏览器管理。远程访问请先配置管理鉴权与 HTTPS。' },
  { name: 'Docker', icon: Container, binary: 'Docker', platforms: [], guide: 'web-docker',
    note: '适用于 Linux x64 和 ARM64。拉取镜像后，按部署指南配置管理令牌、网络与数据卷。' },
  { name: '命令行 CLI', icon: Terminal, binary: 'ipgw-meta', platforms: [0, 1, 2, 3, 4, 5], guide: 'cli',
    note: '包含 ipgw、ipgw-meta 和 ipgw-legacy。首次安装默认使用 ipgw-meta。' },
];
const imageTag = uiVersion.replace(/^ui-v/, '');

function Command({ value }: { value: string }) {
  const [feedback, setFeedback] = useState('');
  async function copy() {
    try {
      await navigator.clipboard.writeText(value);
      setFeedback('已复制');
      window.setTimeout(() => setFeedback(''), 2200);
    } catch {
      setFeedback('请手动复制');
    }
  }
  return <div className="command">
    <code>{value}</code>
    <button type="button" onClick={copy} aria-live="polite" data-copied={feedback === '已复制'}>
      {feedback === '已复制' ? <Check size={15}/> : <Copy size={15}/>}{feedback || '复制'}
    </button>
  </div>;
}

export default function Installer() {
  const [product, choose] = useState(products[0]);
  const [platform, setPlatform] = useState(0);
  const cli = product.binary === 'ipgw-meta';
  const web = product.binary === 'ipgw-web';
  const docker = !product.platforms.length;
  const version = cli ? cliVersion : uiVersion;
  const base = repository + '/releases/download/' + version + '/';
  const [os, arch, target, format] = platforms[platform];
  const windows = os === 'Windows';
  const pkg = product.binary + '-' + target + '.';
  const script = (cli ? 'install' : 'install-ui') + (windows ? '.ps1' : '.sh');
  const command = windows
    ? '.\\' + script + ' -Version ' + version + (web ? ' -Component web' : '')
    : 'bash ./' + script + ' --version ' + version + (web ? ' --component web' : '') +
        (cli ? ' --install-root "$HOME/.local/share/ipgw-meta" --bin-dir "$HOME/.local/bin"' : '');
  const formats = product.binary === 'ipgw-gui' && os === 'Linux' ? ['deb', 'tar.gz']
    : [product.binary === 'ipgw-gui' ? 'zip' : format];
  return <div className="installer">
    <div className="products" role="group" aria-label="安装目标">
      {products.map(item =>
        <button type="button" key={item.name} aria-pressed={item === product} onClick={() => {
          choose(item);
          if (item.platforms.length && !item.platforms.includes(platform)) {
            setPlatform(item.platforms.find(i => platforms[i][0] === os) ?? item.platforms[0]);
          }
        }}><item.icon size={18}/>{item.name}<ChevronRight size={16}/></button>)}
    </div>
    <div className="install-body">
      <div className="install-title"><h3>{product.binary}</h3><code>{docker ? imageTag : version}</code>
        <a href={'/getting-started/' + product.guide + '/'}>{docker ? '部署' : '安装'}指南<ArrowUpRight size={15}/></a>
      </div>
      <p>{product.note}</p>
      {docker ? <>
        <Command value={'docker pull unbalancedcat/ipgw-meta:' + imageTag}/>
        <a href="https://hub.docker.com/r/unbalancedcat/ipgw-meta/tags">Docker Hub <ArrowUpRight size={15}/></a>
      </> : <>
        <div className="platforms" role="group" aria-label="系统与架构">
          {product.platforms.map(i => <button type="button" key={i} aria-pressed={i === platform}
            onClick={() => setPlatform(i)}>{platforms[i][0]} {platforms[i][1]}</button>)}
        </div>
        <div className="downloads">
          {formats.map(ext => <a key={ext} className="primary" href={base + pkg + ext}>
            <Download size={16}/>{os} {arch} · .{ext}</a>)}
          <a href={base + 'SHA256SUMS'}>SHA256SUMS</a>
        </div>
        <div className="script">也可下载<a href={base + script}>{script}</a>，核对 SHA-256 后在{windows ? ' PowerShell ' : '终端'}运行</div>
        <Command key={command} value={command}/>
      </>}
    </div>
  </div>;
}
