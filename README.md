# 码艺字体集

> 在线预览：<https://ali520z.github.io/mayi-font-web/>

一个单页的免费商用字体库：**8,251 款字体**（Free Font 主库 8,144 + 维吾尔语 107，可再合并自己的字体仓库），搜索、分类、点封面用真字体渲染预览、一键下载（自动走最快 GitHub 镜像），也可以复制 GitHub 原始直链。

- 纯静态：`index.html` + 一份数据文件，零框架、零依赖、零追踪
- 深色界面，红黑配色，桌面 / 手机都适配
- 字体文件托管在 GitHub，下载地址 = 加速节点 + 原始直链
- 支持两种字体来源：主库（8144 款）+ 自己的仓库（`extra.json`，目前已接入 **维吾尔语字体包 107 款**）

```
index.html            单页应用（结构 + 样式 + 逻辑都在这一个文件里）
data/fonts.js         生成的数据（约 1.9 MB）
prep/main.go          Go 抓取 / 合并 / 测速程序
extra.example.json    自己的字体仓库配置模板
extra.json            当前生效的配置（维吾尔语字体包）
assets/               图标（logo.png / favicon.ico / favicon.png / logo-src.jpg）
go.mod
.cache/               抓取缓存（可删，重跑会重新抓）
```

## 页面怎么用

| 操作 | 说明 |
| --- | --- |
| 顶部搜索 | 实时过滤字体名 / 路径 / 授权；按 `/` 或 `⌘K` 聚焦，`Esc` 清空 |
| 分类条 | 全部 / **维吾尔语** / 黑体 / 宋体 / 楷体 / 艺术 / 手绘 / 英文 / Google / 其它，带数量；维吾尔语分类内按 **ALKATIP / UKIJ / 其他** 分组 |
| 点封面 | 用**真实字体文件**渲染一段示例文字，可以自己输入内容再试 |
| 下载 | 走当前最快的加速节点，点一下就是直接下载 |
| 复制 | 复制 `raw.githubusercontent.com` 原始直链（主库或你自己的仓库），不经过任何代理 |
| 右上角节点 | 默认自动测速挑最快；也能手动指定或重新测速 |
| 直达链接 | `index.html?cat=google&q=noto`、`index.html?try=0`（直接打开第 1 款的预览） |

加载策略：一次渲染 60 张卡片，滚到底自动加载下一批；图片懒加载 + 骨架屏。

## 把自己的字体加进来

> 当前仓库已经接入了一个实例：**维吾尔语字体包** → <https://github.com/Ali520Z/mayi-fonts>（107 款：UKIJ 86 + ALKATIP 20 + Noto Kufi 1，效果图在仓库 `images/v2/`）。
> 配置见根目录的 `extra.json`，页面顶部会出现「维吾尔语 107」分类。

1. 把 `.ttf` / `.otf` 传到**自己的公开 GitHub 仓库**（建议放 `fonts/` 目录）。私有仓库不行 —— 页面下载用的是匿名 raw 地址。
2. 复制配置模板并改：

   ```bash
   cp extra.example.json extra.json
   ```

   ```json
   {
     "repo": "your-name/your-fonts",
     "branch": "main",
     "dir": "fonts",
     "label": "我的字体",
     "license": "OFL-1.1",
     "home": "https://github.com/your-name/your-fonts",
     "names": { "my-font-regular.ttf": "我的字体 Regular" },
     "licenses": { "my-font-regular.ttf": "OFL-1.1" }
   }
   ```

   | 字段 | 作用 |
   | --- | --- |
   | `repo` | 必填，`owner/name` |
   | `dir` | 只扫描这个目录，留空扫全库 |
   | `label` | 分类名，默认「我的字体」 |
   | `license` | 默认授权，显示在卡片上 |
   | `names` / `licenses` | 按文件名或完整路径单独覆盖 |

3. 重新生成：

   ```bash
   go run ./prep -extra extra.json
   ```

4. 页面顶部会多出「我的字体 N」分类，这些字体**排在最前面**；下载同样走加速节点，复制给的是你自己仓库的 raw 直链。

没有效果图的字体，卡片会**用字体本身现场渲染**名字（进入视口才加载，超过 12MB 的不自动加载），所以不用准备海报。

> 只有你拥有再分发权的字体才能放到公开仓库（OFL-1.1 / IPA 等可以；很多“免费商用”字体只允许使用、不允许再分发）。

## 数据来源

主库文件来自 GitHub 仓库 [`aoteman-123/free-font`](https://github.com/aoteman-123/free-font)（Free Font 的文件镜像），`docs/fonts/**` 下共 **8144 个字体文件**（11.3 GB）；名称 / 授权 / 分类来自 [font.ittools.cc](https://font.ittools.cc/) 的 16 个列表页和仓库里的 `scripts/data.json`。

`go run ./prep` 会：拉文件树 → 抓 16 个页面 → 合并 `data.json` → 并发测速 86 个 ghproxy 节点（留最快 8 个）→ 可选合并 `extra.json` → 写出 `data/fonts.js`。

```bash
go run ./prep                 # 抓取 + 测速 + 生成
go run ./prep -no-probe       # 跳过测速
go run ./prep -refresh        # 忽略 .cache 重新抓页面
go run ./prep -extra extra.json
```

数据结构：

```js
{
  sources: [ { id, label, hub, base, poster } ],   // 0 = 主库，1 = 自己的仓库
  cats:    [ { k: 'mine', n: '我的字体' }, ... ],
  fonts:   [ { n, p, s, l, c, u, pi, src }, ... ]  // src = 来源下标
}
```

## 加速原理（参考 github.akams.cn）

```
原地址  https://raw.githubusercontent.com/<owner>/<repo>/<branch>/<path>
加速后  https://<节点域名>/https://raw.githubusercontent.com/<owner>/<repo>/<branch>/<path>
```

节点回源后原样透传（支持 Range，`Content-Type: application/octet-stream`，所以点了就是直接下载）。
页面照搬了参考站的客户端思路：**并发测速 → 选最快 → 缓存 1 小时**，测速失败自动退回直连。

## 部署

把 `index.html`、`data/`、`assets/` 放到任意静态服务器（或直接双击 `index.html`）。

## 说明

- 加速节点由网友公益维护，失效就在右上角换一个，或复制原地址用下载工具；
- 字体授权以源站 / 仓库说明为准，页面只做展示；
- 图标是你提供的 MAYI 原图，**未做任何裁剪**：头部按原比例完整缩放显示；`favicon` / `apple-touch-icon` 用留黑边的方式缩放成方形。

## 多语言（中文 / ئۇيغۇرچە / English）

顶部搜索框右边的地球图标可切换语言，选择记在 `localStorage`，也支持直达链接 `index.html?lang=ug`、`?lang=en`。

- 只翻译页面固定文案（搜索框、按钮、分类、提示、页脚等），字体数据本身不动
- **维吾尔语**：整页 `dir="rtl"`，界面字体用仓库里的 `ALKATIP-Gezit-Tom-Regular.ttf`，输入框和 placeholder 同样应用该字体
- **英文**：界面字体用 `KodeMono-SemiBold.ttf`
- **中文**：保持系统字体栈
- 界面字体通过 `@font-face` 从 GitHub raw 加载，加载失败自动回退系统字体

## 使用须知弹窗

进入页面会自动弹出一个「使用须知」（中文 / 维文 / 英文随当前语言），说明：资源不保证完整可靠、页面完全免费、纯公益、作者信息与联系方式（3214180791@qq.com · 码艺软件开发 Alim:Jan）。点「我已知晓」或 Esc 关闭，每次进入都会提示。

## 开源协议

页面代码以 **MIT** 协议开源，见 [LICENSE](./LICENSE)。

字体文件与效果图不在本仓库中（在 [Ali520Z/mayi-fonts](https://github.com/Ali520Z/mayi-fonts) 与 Free Font 主库），版权归各字体作者，按各自授权使用；本仓库只包含站点代码、字体元数据和效果图的生成逻辑。



