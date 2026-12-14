# 部署到 OSS / CDN / 静态服务器

页面是纯静态的，没有任何后端，直接放到对象存储就能用。

## 需要上传的文件（共 6 个，约 2.12 MB）

```
index.html
data/fonts.js
assets/logo.png
assets/favicon.ico
assets/favicon.png
assets/apple-touch-icon.png
```

`prep/`、`work/`、`upload/`、`.cache/` 都是开发用的，**不用上传**。
字体文件和效果图不在本站，页面直接从 GitHub / font.ittools.cc 拉取，所以不需要把 GB 级字体放到 OSS。

`deploy/` 目录就是打包好的这 6 个文件，执行 `.\pack-deploy.ps1` 可随时重新生成。

## 阿里云 OSS 设置

1. 新建 Bucket：读写权限 **公共读**，地域选离用户近的。
2. 按上面的目录结构上传（`index.html` 在根目录，保留 `data/`、`assets/` 两层）。
3. 基础设置 → **静态页面**：
   - 默认首页：`index.html`
   - 默认 404 页：`index.html`（可选）
4. 确认 Content-Type：
   - `.html` → `text/html; charset=utf-8`
   - `.js` → `application/javascript`
   - `.png`/`.ico` → `image/png` / `image/x-icon`
   - 如果 `data/fonts.js` 被识别成 `application/octet-stream`，页面会白屏（脚本不执行），务必改过来。
5. HTTPS：OSS 默认的 `*.oss-cn-*.aliyuncs.com` 静态网站域名只支持 HTTP。
   建议绑定自定义域名 + 开启 CDN 并配置证书；剪贴板 API 需要 HTTPS（HTTP 下页面会自动退回 `execCommand`，仍能复制，但体验略差）。
6. 国内地域绑定自定义域名需要域名备案。

## 缓存建议

| 文件 | Cache-Control |
| --- | --- |
| `index.html` | `no-cache` 或 `max-age=60` |
| `data/fonts.js` | `max-age=300`（数据更新后要能较快生效） |
| `assets/*` | `max-age=31536000`（改名或加版本号再更新） |

## 不需要配置 CORS

页面没有对自己域名的 XHR；字体预览走的是 `raw.githubusercontent.com`（它本身返回 `Access-Control-Allow-Origin: *`），效果图是普通 `<img>`。

## 验证

部署后打开首页应看到「使用须知」弹窗，关闭后能看到字体列表；点「预览」能加载字体、点「下载」能拿到文件，即部署成功。

```bash
curl -I https://your-domain/index.html
curl -I https://your-domain/data/fonts.js
```

## 更省事的替代

如果只是想让别人能访问，GitHub Pages / Vercel / Cloudflare Pages 都自带 HTTPS，上传同样的 6 个文件即可，不用备案。
