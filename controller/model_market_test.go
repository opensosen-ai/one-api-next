// model_market_test 模型广场厂商提取与筛选的单元测试。
// Unit tests for the model marketplace vendor derivation and filtering.
// 版本: v0.0.25
// 日期: 2026-12-15
// 作者: opencode
package controller

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/perryles/one-api-next/model"
)

// TestModelVendor_Extract 验证从 `厂商/模型` 提取厂商前缀。
func TestModelVendor_Extract(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"Qwen/Qwen3-14B", "Qwen"},
		{"deepseek-ai/DeepSeek-V3", "deepseek-ai"},
		{"meta-llama/Llama-3.1-8B-Instruct", "meta-llama"},
		{"no-slash-model", ""},
		{"/leading-slash", ""},
		{"", ""},
	}
	for _, c := range cases {
		if got := modelVendor(c.in); got != c.want {
			t.Errorf("modelVendor(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestListModelMarket_VendorFieldAndFilter 验证返回项带 vendor 字段，且 vendor 查询参数可过滤。
func TestListModelMarket_VendorFieldAndFilter(t *testing.T) {
	// 清理可能残留的同名测试数据（含上次失败留下的 disabled 行）
	names := []string{"mk-v/Qwen-Test", "mk-v/GLM-Test", "mk-v/Plain", "mk-v/Disabled"}
	for _, n := range names {
		model.DB.Where("model_name = ?", n).Delete(&model.ModelPrice{})
	}
	seeds := []model.ModelPrice{
		{ModelName: "mk-v/Qwen-Test", InputPrice: 1, OutputPrice: 2, BillingType: model.BillingTypeToken, Enabled: true},
		{ModelName: "mk-v/GLM-Test", InputPrice: 3, OutputPrice: 4, BillingType: model.BillingTypeToken, Enabled: true},
		{ModelName: "mk-v/Plain", InputPrice: 5, OutputPrice: 6, BillingType: model.BillingTypeToken, Enabled: true},
	}
	for i := range seeds {
		if err := model.DB.Create(&seeds[i]).Error; err != nil {
			t.Fatalf("seed %s: %v", seeds[i].ModelName, err)
		}
	}
	// Enabled=false 需走 raw SQL 绕过 GORM 默认值处理
	if err := model.DB.Exec(
		"INSERT INTO model_prices (model_name, input_price, output_price, cached_price, per_request_price, billing_type, enabled, created_at, updated_at) VALUES (?, 0, 0, 0, 0, ?, 0, 0, 0)",
		"mk-v/Disabled", model.BillingTypeToken,
	).Error; err != nil {
		t.Fatalf("seed disabled raw: %v", err)
	}

	query := func(qs string) []ModelMarketItem {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		c.Request = httptest.NewRequest(http.MethodGet, "/api/model_market"+qs, nil)
		ListModelMarket(c)
		var out struct {
			Success bool              `json:"success"`
			Data    []ModelMarketItem `json:"data"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
			t.Fatalf("decode: %v; body=%s", err, w.Body.String())
		}
		if !out.Success {
			t.Fatalf("expected success for %q, body=%s", qs, w.Body.String())
		}
		return out.Data
	}

	// 不传 vendor：返回全部 enabled 模型，每项都带正确 vendor
	all := query("")
	found := map[string]string{}
	for _, it := range all {
		if len(it.ModelName) > 4 && it.ModelName[:4] == "mk-v" {
			found[it.ModelName] = it.Vendor
		}
	}
	if found["mk-v/Qwen-Test"] != "mk-v" || found["mk-v/GLM-Test"] != "mk-v" {
		t.Fatalf("vendor 字段不符: %+v", found)
	}
	if _, ok := found["mk-v/Plain"]; !ok {
		t.Fatalf("无斜杠模型也应返回（vendor 为空串）: %+v", found)
	}
	if _, ok := found["mk-v/Disabled"]; ok {
		t.Fatalf("disabled 模型不应返回")
	}

	// 传 vendor=mk-v：只返回该厂商的模型（含无斜杠的不会命中 mk-v）
	only := query("?vendor=mk-v")
	for _, it := range only {
		if it.Vendor != "mk-v" {
			t.Fatalf("按 vendor 过滤后混入了其它厂商: %+v", it)
		}
	}
	if len(only) < 2 {
		t.Fatalf("按 vendor=mk-v 过滤结果过少: %+v", only)
	}

	// 清理
	for _, n := range names {
		model.DB.Where("model_name = ?", n).Delete(&model.ModelPrice{})
	}
	model.DB.Where("model_name = ?", "mk-v/Disabled").Delete(&model.ModelPrice{})
}
