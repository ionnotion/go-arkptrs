package network

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"time"
)

var (
	arknightsServer = []string{"en", "jp", "kr", "cn", "bili", "tw"}

	networkRoutes = map[string]string{
		"en":   "https://ak-conf.arknights.global/config/prod/official/network_config",
		"jp":   "https://ak-conf.arknights.jp/config/prod/official/network_config",
		"kr":   "https://ak-conf.arknights.kr/config/prod/official/network_config",
		"cn":   "https://ak-conf.hypergryph.com/config/prod/official/network_config",
		"bili": "https://ak-conf.hypergryph.com/config/prod/b/network_config",
		"tw":   "https://ak-conf-tw.gryphline.com/config/prod/official/network_config",
	}

	versionRoutes = map[string]string{
		"hv": "https://ark-us-static-online.yo-star.com/assetbundle/official/Android/version",
	}

	defaultHeaders = map[string]string{
		"Content-Type":    "application/json",
		"X-Unity-Version": "2017.4.39f1",
		"User-Agent":      "Dalvik/2.1.0 (Linux; U; Android 11; KB2000 Build/RP1A.201005.001)",
		"Connection":      "Keep-Alive",
	}
)

// ArknightsDistributor = []string{"yostar", "hypergryph", "bilibili", "longcheng"}

// ArknightsDomain = []string{"gs", "as", "u8", "hu", "hv", "rc", "an", "prean", "sl", "of", "pkgAd", "pkgIOS"}
func GetNetworkConfig(server string) (resp *http.Response, err error) {
	if !slices.ContainsFunc(arknightsServer, func(v string) bool {
		return v == server
	}) {
		err = errors.New("invalid server")
		return
	}

	return newHTTPRequest("GET", networkRoutes[server], http.NoBody)
}

func GetVersionConfig(server string) (resp *http.Response, err error) {
	return newHTTPRequest("GET", versionRoutes["hv"], http.NoBody)
}

func newHTTPRequest(method, url string, body io.Reader) (resp *http.Response, err error) {
	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return
	}

	for k, v := range defaultHeaders {
		req.Header.Set(k, v)
	}

	client := http.Client{Timeout: 60 * time.Second}
	resp, err = client.Do(req)
	if err != nil {
		fmt.Println(resp, err)
		return
	}

	return
}
