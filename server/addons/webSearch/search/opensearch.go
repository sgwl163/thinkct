package search

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

const (
	maxResponseBytes = 4 << 20
	maxBulkDocs      = 500
	defaultAlias     = "websearch-documents"
	indexVersion     = "v1"
)

type object = map[string]any

var _ IndexStore = (*OpenSearch)(nil)

type OpenSearch struct {
	baseURL, alias, index string
	username, password    string
	client                *http.Client
}

func NewOpenSearch() (*OpenSearch, error) {
	base := strings.TrimRight(strings.TrimSpace(os.Getenv("WEBSEARCH_OPENSEARCH_URL")), "/")
	parsed, err := url.Parse(base)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" {
		return nil, errors.New("WEBSEARCH_OPENSEARCH_URL 必须是无凭据、查询参数和片段的 HTTP(S) 地址")
	}
	alias := strings.ToLower(strings.TrimSpace(os.Getenv("WEBSEARCH_INDEX")))
	if alias == "" {
		alias = defaultAlias
	}
	index := alias + "-" + indexVersion
	if !validIndexName(alias) || len(index) > 255 {
		return nil, errors.New("WEBSEARCH_INDEX 不是有效的 OpenSearch 索引别名")
	}
	username, password := os.Getenv("WEBSEARCH_OPENSEARCH_USERNAME"), os.Getenv("WEBSEARCH_OPENSEARCH_PASSWORD")
	if (username == "") != (password == "") || strings.Contains(username, ":") {
		return nil, errors.New("OpenSearch 用户名和密码配置不完整或无效")
	}
	return &OpenSearch{
		baseURL: base, alias: alias, index: index, username: username, password: password,
		client: &http.Client{Timeout: 15 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
	}, nil
}

func validIndexName(s string) bool {
	if s == "" || len(s) > 255 || s[0] == '_' || s[0] == '-' || s[0] == '+' {
		return false
	}
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' || r == '_' || r == '.') {
			return false
		}
	}
	return true
}

type statusError int

func (s statusError) Error() string { return fmt.Sprintf("OpenSearch HTTP %d", s) }

func (o *OpenSearch) request(ctx context.Context, method, path string, body io.Reader, contentType string, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, o.baseURL+path, body)
	if err != nil {
		return errors.New("OpenSearch 请求地址无效")
	}
	if body != nil {
		req.Header.Set("Content-Type", contentType)
	}
	if o.username != "" {
		req.SetBasicAuth(o.username, o.password)
	}
	resp, err := o.client.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if errors.Is(err, context.DeadlineExceeded) {
			return context.DeadlineExceeded
		}
		return errors.New("OpenSearch 请求失败")
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return statusError(resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes+1))
	if err != nil || len(data) > maxResponseBytes {
		return errors.New("OpenSearch 响应过大或无法读取")
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(data, out); err != nil {
		return errors.New("OpenSearch 响应格式无效")
	}
	return nil
}

func (o *OpenSearch) jsonRequest(ctx context.Context, method, path string, body, out any, allowed ...int) error {
	var reader io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(payload)
	}
	if err := o.request(ctx, method, path, reader, "application/json", out); err != nil {
		if code, ok := err.(statusError); ok && isAllowed(int(code), allowed...) {
			return nil
		}
		return err
	}
	return nil
}

func isAllowed(code int, codes ...int) bool {
	for _, allowed := range codes {
		if code == allowed {
			return true
		}
	}
	return false
}

func (o *OpenSearch) indexDefinition() object {
	text := object{"type": "text", "analyzer": "websearch_cjk"}
	analyzer := object{"type": "custom", "tokenizer": "standard", "filter": []string{"cjk_width", "lowercase", "cjk_bigram"}}
	return object{
		"settings": object{"analysis": object{"analyzer": object{"websearch_cjk": analyzer}}},
		"mappings": object{"properties": object{
			"id": object{"type": "keyword"}, "site_id": object{"type": "long"},
			"site_name": object{"type": "keyword"}, "host": object{"type": "keyword"},
			"url":   object{"type": "keyword", "ignore_above": 2048},
			"title": text, "content": text, "snippet": text,
			"language": object{"type": "keyword"}, "weight": object{"type": "integer"},
			"fetched_at": object{"type": "date"}, "published_at": object{"type": "date"},
		}},
		"aliases": object{o.alias: object{"is_write_index": true}},
	}
}

func (o *OpenSearch) aliasState(ctx context.Context) (bool, error) {
	var indices map[string]struct {
		Aliases map[string]*struct {
			Write *bool `json:"is_write_index"`
		} `json:"aliases"`
	}
	err := o.jsonRequest(ctx, http.MethodGet, "/_alias/"+url.PathEscape(o.alias), nil, &indices, http.StatusNotFound)
	if err != nil {
		return false, err
	}
	if len(indices) == 0 {
		return false, nil
	}
	if len(indices) != 1 {
		return false, errors.New("OpenSearch 别名必须仅指向一个版本索引")
	}
	for name, index := range indices {
		if name != o.index && !strings.HasPrefix(name, o.alias+"-v") {
			return false, errors.New("OpenSearch 别名已指向非版本索引，请检查绑定")
		}
		binding, ok := index.Aliases[o.alias]
		if !ok || binding == nil || binding.Write != nil && !*binding.Write {
			return false, errors.New("OpenSearch 别名未配置为可写，请检查绑定")
		}
	}
	return true, nil
}

func (o *OpenSearch) Ensure(ctx context.Context) error {
	bound, err := o.aliasState(ctx)
	if err != nil || bound {
		return err
	}
	// Create the first physical index and its alias atomically. Existing version aliases are never replaced here.
	var result struct {
		Acknowledged bool `json:"acknowledged"`
	}
	err = o.jsonRequest(ctx, http.MethodPut, "/"+url.PathEscape(o.index), o.indexDefinition(), &result, http.StatusOK, http.StatusCreated)
	if err != nil {
		if err == statusError(http.StatusBadRequest) || err == statusError(http.StatusConflict) {
			if alreadyBound, checkErr := o.aliasState(ctx); checkErr == nil && alreadyBound {
				return nil
			}
		}
		return fmt.Errorf("创建 OpenSearch 版本索引失败: %w", err)
	}
	if !result.Acknowledged {
		return errors.New("OpenSearch 未确认创建版本索引")
	}
	return nil
}

func (o *OpenSearch) Index(ctx context.Context, docs []Document) error {
	if len(docs) > maxBulkDocs {
		return fmt.Errorf("单次索引文档数不能超过 %d", maxBulkDocs)
	}
	ids := make([]string, len(docs))
	for i := range docs {
		ids[i] = docs[i].ID
	}
	return o.bulk(ctx, "index", ids, docs)
}

func (o *OpenSearch) Delete(ctx context.Context, ids []string) error {
	return o.bulk(ctx, "delete", ids, nil)
}

func (o *OpenSearch) bulk(ctx context.Context, action string, ids []string, docs []Document) error {
	if len(ids) == 0 {
		return nil
	}
	if len(ids) > maxBulkDocs {
		return fmt.Errorf("单次处理文档数不能超过 %d", maxBulkDocs)
	}
	var body bytes.Buffer
	encoder := json.NewEncoder(&body)
	for i, id := range ids {
		if strings.TrimSpace(id) == "" || strings.ContainsAny(id, "\r\n") || len(id) > 512 {
			return errors.New("索引文档 ID 无效")
		}
		if err := encoder.Encode(object{action: object{"_index": o.alias, "_id": id}}); err != nil {
			return err
		}
		if action == "index" {
			doc := docs[i]
			doc.Host = normalizeHost(doc.Host)
			if doc.Weight < 0 {
				return errors.New("站点权重不能为负值")
			}
			if err := encoder.Encode(doc); err != nil {
				return err
			}
		}
	}
	var result struct {
		Errors *bool `json:"errors"`
		Items  []map[string]struct {
			ID     string          `json:"_id"`
			Status int             `json:"status"`
			Result string          `json:"result"`
			Error  json.RawMessage `json:"error"`
		} `json:"items"`
	}
	if err := o.request(ctx, http.MethodPost, "/_bulk?require_alias=true", &body, "application/x-ndjson", &result); err != nil {
		return err
	}
	if result.Errors == nil || len(result.Items) != len(ids) {
		return errors.New("OpenSearch 批量操作响应不完整")
	}
	for i, item := range result.Items {
		op, ok := item[action]
		if !ok || len(item) != 1 || op.ID != ids[i] {
			return errors.New("OpenSearch 批量操作响应不匹配")
		}
		if action == "delete" && op.Status == http.StatusNotFound && op.Result == "not_found" && len(op.Error) == 0 {
			continue
		}
		if len(op.Error) > 0 || op.Status < 200 || op.Status >= 300 {
			return fmt.Errorf("OpenSearch %s 第 %d 项失败 (HTTP %d)", action, i+1, op.Status)
		}
	}
	if *result.Errors && action != "delete" {
		return errors.New("OpenSearch 批量操作失败")
	}
	return nil
}
