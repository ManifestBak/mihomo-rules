package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

var httpClient = &http.Client{Timeout: 5 * time.Minute}

type release struct {
	TagName string  `json:"tag_name"`
	Name    string  `json:"name"`
	Assets  []asset `json:"assets"`
}

type asset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
}

func (r *release) find(name string) *asset {
	for i := range r.Assets {
		if r.Assets[i].Name == name {
			return &r.Assets[i]
		}
	}
	return nil
}

func newRequest(url string) (*http.Request, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	// Actions 里带上 token，避免匿名调用 API 的速率限制
	if token := os.Getenv("GITHUB_TOKEN"); token != "" && strings.HasPrefix(url, "https://api.github.com/") {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req, nil
}

func get(url string) ([]byte, error) {
	log.Println("download", url)
	req, err := newRequest(url)
	if err != nil {
		return nil, err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: HTTP %d", url, resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func latestRelease(repo string) (*release, error) {
	data, err := get("https://api.github.com/repos/" + repo + "/releases/latest")
	if err != nil {
		return nil, err
	}
	var r release
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, err
	}
	if r.TagName == "" {
		return nil, fmt.Errorf("%s: latest release has no tag", repo)
	}
	return &r, nil
}

// downloadAsset 下载 release 里的文件，有 <name>.sha256sum 时校验
func downloadAsset(r *release, name string) ([]byte, error) {
	a := r.find(name)
	if a == nil {
		return nil, fmt.Errorf("%s not found in release %s", name, r.TagName)
	}
	data, err := get(a.URL)
	if err != nil {
		return nil, err
	}
	sum := r.find(name + ".sha256sum")
	if sum == nil {
		log.Printf("warn: %s has no checksum file, skip verify", name)
		return data, nil
	}
	remote, err := get(sum.URL)
	if err != nil {
		return nil, err
	}
	fields := strings.Fields(string(remote))
	if len(fields) == 0 {
		return nil, errors.New("empty checksum file " + sum.Name)
	}
	local := sha256.Sum256(data)
	if !strings.EqualFold(hex.EncodeToString(local[:]), fields[0]) {
		return nil, fmt.Errorf("%s checksum mismatch", name)
	}
	return data, nil
}

// publishedVersion 读取本仓库发布分支上的 version.txt；分支或文件不存在时返回空串
func publishedVersion(repo, branch string) string {
	if repo == "" {
		return ""
	}
	data, err := get("https://raw.githubusercontent.com/" + repo + "/" + branch + "/version.txt")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

// setOutput 写 GitHub Actions 的 step 输出；本地运行时什么也不做
func setOutput(name, value string) {
	path := os.Getenv("GITHUB_OUTPUT")
	if path == "" {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	fmt.Fprintf(f, "%s=%s\n", name, value)
}
