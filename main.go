package main

import (
	"bytes"
	"io"
	"log"
	"net/http"
	"strings"
)

const proxyPort = ":8080"

func main() {
	log.Printf(" 🔥 Reverse proxy on %s", proxyPort)

	// /honeybee/api/* 요청은 메인 서버로 전달 + shadow 서버로 비동기 미러 전송
	http.HandleFunc("/honeybee/api/", mirrorProxy("http://localhost:8081", "http://localhost:8082", "/honeybee"))

	// /honeybee/* 요청은 메인 서버(honeybee)로만 전달
	http.HandleFunc("/honeybee/", singleProxy("http://localhost:8081", "/honeybee"))

	// /shadow/* 요청은 shadow 서버로만 전달
	http.HandleFunc("/shadow/", singleProxy("http://localhost:8082", "/shadow"))

	// HTTP 서버 시작
	log.Fatal(http.ListenAndServe(proxyPort, nil))
}

// honeybee의 API 요청을 main 서버에 전달하고, shadow 서버에도 미러링 전송
func mirrorProxy(primaryBase, mirrorBase, prefix string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 경로 및 쿼리 문자열 구성
		path := strings.TrimPrefix(r.URL.Path, prefix)
		query := r.URL.RawQuery

		primaryURL := primaryBase + path
		mirrorURL := mirrorBase + path
		if query != "" {
			primaryURL += "?" + query
			mirrorURL += "?" + query
		}

		// 요청 본문 복사 (Body는 한 번만 읽을 수 있으므로 복사 필요)
		body, _ := io.ReadAll(r.Body)
		r.Body.Close()

		// 메인 서버로 프록시 요청
		status, headers, respBody := forward(r, primaryURL, body, prefix)

		// shadow 서버로 비동기 미러 전송 (실패해도 사용자에겐 영향 없음)
		go forward(r, mirrorURL, body, prefix)

		// 사용자에게 메인 서버 응답 전달
		writeResponse(w, status, headers, respBody)
	}
}

// 일반적인 프록시 함수: 요청을 특정 baseURL로 전달 (쿼리 문자열 포함)
func singleProxy(base, prefix string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 프록시 대상 경로 구성
		path := strings.TrimPrefix(r.URL.Path, prefix)
		fullURL := base + path
		if r.URL.RawQuery != "" {
			fullURL += "?" + r.URL.RawQuery
		}

		// 요청 본문 복사
		body, _ := io.ReadAll(r.Body)
		r.Body.Close()

		// 프록시 전송
		status, headers, respBody := forward(r, fullURL, body, prefix)

		// 응답 전달
		writeResponse(w, status, headers, respBody)
	}
}

// 실제 HTTP 요청을 만들어 전송하고, 응답을 받아 반환하는 함수
func forward(r *http.Request, url string, body []byte, prefix string) (int, http.Header, []byte) {
	log.Printf("➡️  %s %s → %s", r.Method, r.URL.Path, url)

	// 새로운 요청 생성
	req, _ := http.NewRequest(r.Method, url, io.NopCloser(bytes.NewReader(body)))
	req.Header = r.Header.Clone()

	// 프록시용 헤더 설정 (Nginx 스타일)
	req.Header.Set("X-Forwarded-For", getIP(r))
	req.Header.Set("X-Original-URL", r.URL.RequestURI())

	// 리다이렉트 추적 방지 (Location 응답을 그대로 사용자에게 전달)
	client := &http.Client{CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
		return http.ErrUseLastResponse
	}}

	// 실제 요청 실행
	resp, err := client.Do(req)
	if err != nil {
		log.Printf("❌ proxy error: %v", err)
		return http.StatusBadGateway, nil, []byte("proxy error")
	}
	defer resp.Body.Close()

	// 응답 본문 읽기
	respBody, _ := io.ReadAll(resp.Body)
	log.Printf("⬅️  %d %s", resp.StatusCode, url)

	return resp.StatusCode, resp.Header, respBody
}

// 응답 헤더 및 본문을 클라이언트에게 전달
func writeResponse(w http.ResponseWriter, status int, headers http.Header, body []byte) {
	for k, v := range headers {
		for _, vv := range v {
			w.Header().Add(k, vv)
		}
	}
	w.WriteHeader(status)
	w.Write(body)
}

// 클라이언트 IP 추출 (리버스 프록시 환경 고려)
func getIP(r *http.Request) string {
	if ip := r.Header.Get("X-Forwarded-For"); ip != "" {
		return ip
	}
	if i := strings.LastIndex(r.RemoteAddr, ":"); i != -1 {
		return r.RemoteAddr[:i]
	}
	return r.RemoteAddr
}
