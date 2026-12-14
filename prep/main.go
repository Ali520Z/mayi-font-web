// fontprep 抓取 font.ittools.cc（Free Font，8144 款商用免费字体）的字体清单，
// 合并 GitHub 仓库里的文件大小，测速 github.akams.cn 同款加速节点，
// 可选合并“自己的字体仓库”，最后输出给“套壳”页面用的 data/fonts.js。
//
// 用法：
//
//	go run ./prep                          # 抓取 + 测速 + 生成 data/fonts.js
//	go run ./prep -no-probe                # 跳过测速
//	go run ./prep -extra extra.json        # 额外合并自己的字体仓库
//	go run ./prep -refresh                 # 忽略 .cache 重新抓页面
//
// extra.json 格式见仓库根目录的 extra.example.json。
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	defaultRepo   = "aoteman-123/free-font"
	defaultBranch = "main"
	siteBase      = "https://font.ittools.cc"
	probeFile     = "https://raw.githubusercontent.com/microsoft/vscode/main/resources/linux/code.png"
	cacheDir      = ".cache"
)

var fontExts = map[string]bool{".ttf": true, ".otf": true, ".ttc": true, ".woff": true, ".woff2": true}

// ---------------------------------------------------------------- 输出结构

type outSource struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Hub    string `json:"hub"`
	Base   string `json:"base"`
	Poster string `json:"poster,omitempty"` // 预览图前缀，没有就留空（页面会用真字体现渲染）
}

type outFont struct {
	Name    string `json:"n"`
	Path    string `json:"p"`
	Size    int64  `json:"s"`
	License string `json:"l,omitempty"`
	Cat     string `json:"c"`
	Home    string `json:"u,omitempty"`
	RepoPi  bool   `json:"pi,omitempty"`  // 仓库里也有同名效果图（主仓库兜底用）
	Src     int    `json:"src,omitempty"` // 0 = 主仓库，1 = 自己的仓库
}

type outCat struct {
	Key  string `json:"k"`
	Name string `json:"n"`
}

type outNode struct {
	Value string `json:"v"`
	Label string `json:"l"`
	MS    int64  `json:"ms"`
}

type outData struct {
	Generated string      `json:"generated"`
	Source    string      `json:"source"`
	Nodes     []outNode   `json:"nodes"`
	Cats      []outCat    `json:"cats"`
	Sources   []outSource `json:"sources"`
	Fonts     []outFont   `json:"fonts"`
}

var cats = []outCat{
	{"mine", "我的字体"},
	{"hei", "黑体"}, {"song", "宋体"}, {"kai", "楷体"}, {"art", "艺术"},
	{"hand", "手绘"}, {"english", "英文"}, {"google", "Google"}, {"other", "其它"},
}

var typeToCat = map[string]string{
	"黑体": "hei", "宋体": "song", "楷体": "kai", "艺术体": "art", "手绘体": "hand",
}

// ---------------------------------------------------------------- main

func main() {
	repo := flag.String("repo", defaultRepo, "主字体仓库 owner/name")
	branch := flag.String("branch", defaultBranch, "主仓库分支")
	out := flag.String("out", "data/fonts.js", "输出文件")
	topN := flag.Int("probe-top", 8, "保留前 N 个最快节点")
	noProbe := flag.Bool("no-probe", false, "跳过节点测速")
	refresh := flag.Bool("refresh", false, "忽略本地缓存重新抓取")
	extraPath := flag.String("extra", "", "自己的字体仓库配置（JSON），见 extra.example.json")
	limit := flag.Int("limit", 0, "只输出前 N 条（调试用，0 表示全部）")
	flag.Parse()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	rawBase := fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/", *repo, *branch)
	fmt.Printf("主字体库 : %s@%s\n", *repo, *branch)
	fmt.Printf("页面来源 : %s\n", siteBase)

	tree, err := loadTree(ctx, *repo, *branch, *refresh)
	check(err, "拉取仓库文件树")

	fonts := buildFonts(ctx, tree, *refresh)

	sources := []outSource{{
		ID:     "main",
		Label:  "Free Font",
		Hub:    "https://github.com/" + *repo,
		Base:   rawBase,
		Poster: siteBase + "/images/",
	}}

	if *extraPath != "" {
		cfg, err := readExtra(*extraPath)
		check(err, "读取 extra 配置")
		extra, src, err := loadExtra(ctx, cfg, *refresh)
		if err != nil {
			fmt.Printf("  ! 自己的字体仓库加载失败：%v\n", err)
		} else if len(extra) > 0 {
			fonts = append(extra, fonts...)
			sources = append(sources, src)
			if cfg.Label != "" {
				cats[0].Name = cfg.Label
			}
			var sz int64
			for _, f := range extra {
				sz += f.Size
			}
			fmt.Printf("我的字体 : %d 款，%.1f MB（%s）\n", len(extra), float64(sz)/1024/1024, cfg.Repo)
		} else {
			fmt.Printf("  ! 自己的字体仓库里没找到字体文件（%s）\n", cfg.Repo)
		}
	}

	sortFonts(fonts)
	if *limit > 0 && len(fonts) > *limit {
		fonts = fonts[:*limit]
	}

	nodes := []outNode{{Value: "", Label: "直连"}}
	if !*noProbe {
		nodes = probeNodes(ctx, *topN)
	}

	var total int64
	for _, f := range fonts {
		total += f.Size
	}

	payload := outData{
		Generated: time.Now().Format("2006-01-02 15:04:05"),
		Source:    siteBase + "/",
		Nodes:     nodes,
		Cats:      cats,
		Sources:   sources,
		Fonts:     fonts,
	}

	var buf strings.Builder
	buf.WriteString("/* 由 prep/main.go 自动生成，请勿手改。\n")
	buf.WriteString("   生成：" + payload.Generated + "\n")
	for _, s := range sources {
		buf.WriteString("   " + s.Label + "：" + s.Hub + "\n")
	}
	buf.WriteString("*/\n")
	buf.WriteString("window.FONT_DATA = ")
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(true)
	enc.SetIndent("", "  ")
	check(enc.Encode(payload), "序列化数据")

	if dir := filepath.Dir(*out); dir != "." {
		check(os.MkdirAll(dir, 0o755), "创建输出目录")
	}
	check(os.WriteFile(*out, []byte(buf.String()), 0o644), "写入 "+*out)

	counts := map[string]int{}
	for _, f := range fonts {
		counts[f.Cat]++
	}
	fmt.Printf("字体总数 : %d 款，%.1f GB\n", len(fonts), float64(total)/1024/1024/1024)
	for _, c := range cats {
		if counts[c.Key] > 0 {
			fmt.Printf("  %-8s %d\n", c.Name, counts[c.Key])
		}
	}
	fmt.Printf("加速节点 : %d 个，首选 %q\n", len(nodes), nodes[0].Value)
	fmt.Printf("已写入   : %s（%.0f KB）\n", *out, float64(len(buf.String()))/1024)
}

func sortFonts(fonts []outFont) {
	sort.SliceStable(fonts, func(i, j int) bool {
		// 自己的字体排在主库后面（页面“全部”里不会顶到最上面）
		if fonts[i].Src != fonts[j].Src {
			return fonts[i].Src < fonts[j].Src
		}
		if fonts[i].Cat != fonts[j].Cat {
			return catOrder(fonts[i].Cat) < catOrder(fonts[j].Cat)
		}
		return strings.ToLower(fonts[i].Name) < strings.ToLower(fonts[j].Name)
	})
}

func catOrder(c string) int {
	for i, x := range cats {
		if x.Key == c {
			return i
		}
	}
	return len(cats)
}

// ---------------------------------------------------------------- 主仓库

type treeEntry struct {
	Path string `json:"path"`
	Type string `json:"type"`
	Size int64  `json:"size"`
}

type treeResp struct {
	Tree []treeEntry `json:"tree"`
}

func loadTree(ctx context.Context, repo, branch string, refresh bool) ([]treeEntry, error) {
	cache := filepath.Join(cacheDir, "tree.json")
	var body []byte
	var err error
	if !refresh {
		body, _ = os.ReadFile(cache)
	}
	if len(body) == 0 {
		body, err = fetch(ctx, fmt.Sprintf("https://api.github.com/repos/%s/git/trees/%s?recursive=1", repo, branch))
		if err != nil {
			return nil, err
		}
		_ = os.MkdirAll(cacheDir, 0o755)
		_ = os.WriteFile(cache, body, 0o644)
	}
	var tr treeResp
	if err := json.Unmarshal(body, &tr); err != nil {
		return nil, err
	}
	return tr.Tree, nil
}

type fontMeta struct {
	title   string
	license string
	home    string
	cat     string
}

type pageSpec struct{ url, cat, name string }

func pages() []pageSpec {
	ps := []pageSpec{
		{siteBase + "/", "", "home"},
		{siteBase + "/hei", "hei", "hei"},
		{siteBase + "/song", "song", "song"},
		{siteBase + "/kai", "kai", "kai"},
		{siteBase + "/art", "art", "art"},
		{siteBase + "/handwriting", "hand", "handwriting"},
		{siteBase + "/english", "english", "english"},
		{siteBase + "/open-source", "", "open-source"},
	}
	for i := 1; i <= 8; i++ {
		ps = append(ps, pageSpec{fmt.Sprintf("%s/google%d", siteBase, i), "google", fmt.Sprintf("google%d", i)})
	}
	return ps
}

// 页面里引号风格不统一（首页用双引号，分类/Google 页用单引号），两种都要吃下
var hrefRe = regexp.MustCompile(`href=['"]([^'"]*preview[^'"]*)['"]`)

func buildFonts(ctx context.Context, tree []treeEntry, refresh bool) []outFont {
	meta := map[string]fontMeta{}
	for _, p := range pages() {
		body, err := loadPage(ctx, p, refresh)
		if err != nil {
			fmt.Printf("  ! 页面抓取失败 %s: %v\n", p.url, err)
			continue
		}
		parsePage(body, p.cat, meta)
	}

	dataMeta := loadDataJSON(ctx, refresh)

	posterSet := map[string]bool{}
	for _, t := range tree {
		if t.Type == "blob" && strings.HasPrefix(t.Path, "docs/images/") && strings.HasSuffix(t.Path, "-poster.jpg") {
			posterSet[t.Path] = true
		}
	}

	var fonts []outFont
	for _, t := range tree {
		if t.Type != "blob" || !strings.HasPrefix(t.Path, "docs/fonts/") {
			continue
		}
		if !fontExts[strings.ToLower(path.Ext(t.Path))] {
			continue
		}
		rel := strings.TrimPrefix(t.Path, "docs/")
		f := outFont{Path: t.Path, Size: t.Size}
		m := meta[rel]
		d := dataMeta[rel]

		f.Name = firstNonEmpty(m.title, d.Name, strings.TrimSuffix(path.Base(rel), path.Ext(rel)))
		f.License = firstNonEmpty(m.license, d.License)
		f.Home = firstNonEmpty(m.home, d.Home)
		f.Cat = pickCat(rel, d.Type, m.cat)
		f.RepoPi = posterSet["docs/images/"+f.Name+"-poster.jpg"]
		fonts = append(fonts, f)
	}
	return fonts
}

func pickCat(rel, dataType, pageCat string) string {
	switch {
	case strings.HasPrefix(rel, "fonts/google/"):
		return "google"
	case strings.HasPrefix(rel, "fonts/english/"):
		return "english"
	}
	if c, ok := typeToCat[dataType]; ok {
		return c
	}
	if pageCat != "" {
		return pageCat
	}
	return "other"
}

func parsePage(body []byte, pageCat string, meta map[string]fontMeta) {
	for _, m := range hrefRe.FindAllSubmatch(body, -1) {
		href := string(m[1])
		qi := strings.Index(href, "?")
		if qi < 0 {
			continue
		}
		q := strings.ReplaceAll(href[qi+1:], "&amp;", "&")
		vals, err := url.ParseQuery(q)
		if err != nil {
			continue
		}
		p := strings.TrimPrefix(vals.Get("p"), "/")
		if !strings.HasPrefix(p, "fonts/") {
			continue
		}
		old := meta[p]
		meta[p] = fontMeta{
			title:   firstNonEmpty(vals.Get("t"), old.title),
			license: firstNonEmpty(vals.Get("l"), old.license),
			home:    firstNonEmpty(vals.Get("u"), old.home),
			cat:     firstNonEmpty(pageCat, old.cat),
		}
	}
}

func loadPage(ctx context.Context, p pageSpec, refresh bool) ([]byte, error) {
	cache := filepath.Join(cacheDir, "pages", p.name+".html")
	if !refresh {
		if b, err := os.ReadFile(cache); err == nil && len(b) > 1000 {
			return b, nil
		}
	}
	b, err := fetch(ctx, p.url)
	if err != nil {
		return nil, err
	}
	_ = os.MkdirAll(filepath.Join(cacheDir, "pages"), 0o755)
	_ = os.WriteFile(cache, b, 0o644)
	time.Sleep(400 * time.Millisecond) // 对源站温柔一点
	return b, nil
}

// ---------------------------------------------------------------- data.json

type dataEntry struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Home    string `json:"home"`
	Type    string `json:"type"`
	License string `json:"license"`
}

func loadDataJSON(ctx context.Context, refresh bool) map[string]dataEntry {
	out := map[string]dataEntry{}
	cache := filepath.Join(cacheDir, "data.json")
	var body []byte
	if !refresh {
		body, _ = os.ReadFile(cache)
	}
	if len(body) == 0 {
		var err error
		body, err = fetch(ctx, fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/scripts/data.json", defaultRepo, defaultBranch))
		if err != nil {
			fmt.Printf("  ! data.json 拉取失败: %v\n", err)
			return out
		}
		_ = os.MkdirAll(cacheDir, 0o755)
		_ = os.WriteFile(cache, body, 0o644)
	}
	var list []dataEntry
	if err := json.Unmarshal(body, &list); err != nil {
		fmt.Printf("  ! data.json 解析失败: %v\n", err)
		return out
	}
	for _, d := range list {
		out[strings.TrimPrefix(d.Path, "/")] = d
	}
	return out
}

// ---------------------------------------------------------------- 自己的字体仓库

type extraConfig struct {
	Repo     string            `json:"repo"`             // 必填：owner/name
	Branch   string            `json:"branch"`           // 默认 main
	Dir      string            `json:"dir"`              // 只扫描这个目录，留空扫全库
	Label    string            `json:"label"`            // 分类名，默认“我的字体”
	License  string            `json:"license"`          // 默认授权，如 OFL-1.1 / 商免
	Home     string            `json:"home"`             // 字体来源页，默认仓库地址
	Images   string            `json:"images"`           // 效果图目录（<显示名>-poster.jpg），可留空
	Names    map[string]string `json:"names"`            // 文件名/路径 -> 显示名
	Licenses map[string]string `json:"licenses"`         // 文件名/路径 -> 授权
	Token    string            `json:"token,omitempty"`  // 私有仓库才需要（不推荐把 token 写进文件）
}

func readExtra(p string) (*extraConfig, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	var c extraConfig
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	if c.Repo == "" || !strings.Contains(c.Repo, "/") {
		return nil, fmt.Errorf("extra 配置里的 repo 需要是 owner/name")
	}
	if c.Branch == "" {
		c.Branch = "main"
	}
	if c.Label == "" {
		c.Label = "我的字体"
	}
	if c.Home == "" {
		c.Home = "https://github.com/" + c.Repo
	}
	return &c, nil
}

func loadExtra(ctx context.Context, cfg *extraConfig, refresh bool) ([]outFont, outSource, error) {
	src := outSource{
		ID:    "mine",
		Label: cfg.Label,
		Hub:   "https://github.com/" + cfg.Repo,
		Base:  fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/", cfg.Repo, cfg.Branch),
	}
	if cfg.Images != "" {
		src.Poster = src.Base + strings.Trim(cfg.Images, "/") + "/"
	}
	tree, err := loadRepoTree(ctx, cfg, refresh)
	if err != nil {
		return nil, src, err
	}

	dir := strings.Trim(cfg.Dir, "/")
	var fonts []outFont
	for _, t := range tree {
		if t.Type != "blob" || !fontExts[strings.ToLower(path.Ext(t.Path))] {
			continue
		}
		if dir != "" && !strings.HasPrefix(t.Path, dir+"/") && t.Path != dir {
			continue
		}
		base := strings.TrimSuffix(path.Base(t.Path), path.Ext(t.Path))
		f := outFont{
			Name:    firstNonEmpty(cfg.Names[t.Path], cfg.Names[path.Base(t.Path)], base),
			Path:    t.Path,
			Size:    t.Size,
			License: firstNonEmpty(cfg.Licenses[t.Path], cfg.Licenses[path.Base(t.Path)], cfg.License),
			Cat:     "mine",
			Home:    cfg.Home,
			Src:     1,
		}
		fonts = append(fonts, f)
	}
	sort.Slice(fonts, func(i, j int) bool { return strings.ToLower(fonts[i].Name) < strings.ToLower(fonts[j].Name) })
	return fonts, src, nil
}

func loadRepoTree(ctx context.Context, cfg *extraConfig, refresh bool) ([]treeEntry, error) {
	cache := filepath.Join(cacheDir, "extra-"+strings.ReplaceAll(cfg.Repo, "/", "-")+".json")
	var body []byte
	if !refresh {
		body, _ = os.ReadFile(cache)
	}
	if len(body) == 0 {
		hdr := map[string]string{}
		if cfg.Token != "" {
			hdr["Authorization"] = "Bearer " + cfg.Token
		}
		var err error
		body, err = fetchWithHeaders(ctx, fmt.Sprintf(
			"https://api.github.com/repos/%s/git/trees/%s?recursive=1", cfg.Repo, cfg.Branch), hdr)
		if err != nil {
			return nil, err
		}
		_ = os.MkdirAll(cacheDir, 0o755)
		_ = os.WriteFile(cache, body, 0o644)
	}
	var tr treeResp
	if err := json.Unmarshal(body, &tr); err != nil {
		return nil, err
	}
	return tr.Tree, nil
}

// ---------------------------------------------------------------- 节点测速

var nodeLineRe = regexp.MustCompile(`label:\s*"([^"]*)"\s*,\s*value:\s*"([^"]*)"`)

func probeNodes(ctx context.Context, topN int) []outNode {
	candidates := fetchNodeList(ctx)
	fmt.Printf("节点测速 : 共 %d 个候选\n", len(candidates))

	results := make([]outNode, len(candidates))
	ok := make([]bool, len(candidates))
	sem := make(chan struct{}, 8)
	var wg sync.WaitGroup
	client := &http.Client{Timeout: 8 * time.Second}

	for i, n := range candidates {
		wg.Add(1)
		go func(i int, n outNode) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			prefix := ""
			if n.Value != "" {
				prefix = "https://" + n.Value + "/"
			}
			ms, good := probeOne(ctx, client, prefix+probeFile)
			n.MS = ms
			results[i], ok[i] = n, good
		}(i, n)
	}
	wg.Wait()

	alive := []outNode{}
	hasDirect := false
	for i, n := range results {
		if !ok[i] {
			continue
		}
		if n.Value == "" {
			hasDirect = true
		}
		alive = append(alive, n)
	}
	sort.Slice(alive, func(i, j int) bool { return alive[i].MS < alive[j].MS })
	if len(alive) > topN {
		alive = alive[:topN]
	}
	for _, n := range alive {
		host := "直连 raw.githubusercontent.com"
		if n.Value != "" {
			host = n.Value
		}
		fmt.Printf("  %-40s %5d ms\n", host, n.MS)
	}
	if len(alive) == 0 {
		fmt.Println("  全部节点不可用，回退为直连")
		return []outNode{{Value: "", Label: "直连", MS: 0}}
	}
	if !hasDirect {
		alive = append(alive, outNode{Value: "", Label: "直连", MS: 9999})
	}
	return alive
}

func probeOne(ctx context.Context, c *http.Client, u string) (int64, bool) {
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return 0, false
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 fontprep/2.0")
	req.Header.Set("Range", "bytes=0-65535")
	resp, err := c.Do(req)
	if err != nil {
		return 0, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		return 0, false
	}
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if len(b) < 512 || strings.HasPrefix(strings.TrimSpace(string(b)), "<") {
		return 0, false
	}
	return time.Since(start).Milliseconds(), true
}

func fetchNodeList(ctx context.Context) []outNode {
	const src = "https://raw.githubusercontent.com/hubporg/ghproxy-next/main/components/nodes.ts"
	body, err := fetch(ctx, src)
	if err != nil {
		fmt.Println("警告：节点列表拉取失败，使用内置列表")
		return append([]outNode(nil), builtinNodes...)
	}
	out := []outNode{{Value: "", Label: "直连"}}
	for _, m := range nodeLineRe.FindAllStringSubmatch(string(body), -1) {
		v := m[2]
		if v == "" || !isASCII(v) {
			continue
		}
		out = append(out, outNode{Value: v, Label: m[1]})
	}
	if len(out) <= 1 {
		return append([]outNode(nil), builtinNodes...)
	}
	return out
}

var builtinNodes = []outNode{
	{Value: "", Label: "直连"},
	{Value: "ghproxy.icu", Label: "contribute"},
	{Value: "gh-proxy.com", Label: "contribute"},
	{Value: "gh.dpik.top", Label: "contribute"},
}

// ---------------------------------------------------------------- 小工具

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] > 127 {
			return false
		}
	}
	return true
}

func fetch(ctx context.Context, u string) ([]byte, error) {
	return fetchWithHeaders(ctx, u, nil)
}

func fetchWithHeaders(ctx context.Context, u string, hdr map[string]string) ([]byte, error) {
	client := &http.Client{Timeout: 120 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 fontprep/2.0")
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: HTTP %d", u, resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func check(err error, what string) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "失败：%s: %v\n", what, err)
		os.Exit(1)
	}
}
