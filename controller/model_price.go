package controller

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/perryles/one-api-next/model"
)

// ⚠️ Deprecated: 仅 RootAuth 可见，返回 model_price 全量字段（含 enabled=false 与计费详情）。
//   前端下拉等只读场景请改用 ListModelPriceOptions（路径 /api/model_price/options，AdminAuth）。
//   本接口仅保留给 root 角色查看完整模型定价。
//
// Deprecated: prefer ListModelPriceOptions for read-only model lists used in UI dropdowns.
func GetAllModelPrices(c *gin.Context) {
	prices, err := model.GetAllModelPrices()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    prices,
	})
}

// ListModelPriceOptions 返回 model_price 表中所有 enabled=true 模型的 model_name 列表，
// 仅供前端渠道编辑弹窗等场景作为模型候选下拉使用。AdminAuth 即可访问，
// 与 RootAuth 保护的 GetAllModelPrices 隔离。
// 仅返回 model_name 字符串切片，节省带宽，避免把计费字段泄漏到下拉 UI。
// 版本: v0.0.19
// 日期: 2026-09-13
func ListModelPriceOptions(c *gin.Context) {
	var prices []model.ModelPrice
	if err := model.DB.Where("enabled = ?", true).
		Order("model_name asc").
		Find(&prices).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}
	names := make([]string, 0, len(prices))
	for _, p := range prices {
		if p.ModelName != "" {
			names = append(names, p.ModelName)
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    names,
	})
}

// ModelMarketItem 是「模型广场」对外暴露的只读模型条目。
// 仅包含展示所需字段，不含 enabled / 时间戳等管理字段。
// Vendor 取自模型名 `厂商/模型` 的厂商前缀（无前缀时为空串）。
//
// 版本: v0.0.25
// 日期: 2026-12-15
type ModelMarketItem struct {
	ModelName       string  `json:"model_name"`
	Vendor          string  `json:"vendor"`
	InputPrice      float64 `json:"input_price"`
	OutputPrice     float64 `json:"output_price"`
	CachedPrice     float64 `json:"cached_price"`
	PerRequestPrice float64 `json:"per_request_price"`
	BillingType     string  `json:"billing_type"`
}

// modelVendor 从 `厂商/模型` 形式的模型名中提取厂商前缀；无 `/` 时返回空串。
func modelVendor(modelName string) string {
	if i := strings.Index(modelName, "/"); i > 0 {
		return modelName[:i]
	}
	return ""
}

// ListModelMarket 返回「模型广场」列表：所有 enabled=true 的模型及其原始单价。
// 登录用户（UserAuth）即可访问；只读，不暴露管理字段，也不做分组过滤。
// 价格口径为 model_prices 表中的原始单价（管理员录入值），不做分组折扣折算。
// 可选查询参数 vendor：按厂商前缀过滤（认证由前端保证必选；此处仅做过滤）。
//
// 版本: v0.0.25
// 日期: 2026-12-15
func ListModelMarket(c *gin.Context) {
	vendorFilter := strings.TrimSpace(c.Query("vendor"))
	var prices []model.ModelPrice
	if err := model.DB.Where("enabled = ?", true).
		Order("model_name asc").
		Find(&prices).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}
	items := make([]ModelMarketItem, 0, len(prices))
	for _, p := range prices {
		if p.ModelName == "" {
			continue
		}
		v := modelVendor(p.ModelName)
		if vendorFilter != "" && v != vendorFilter {
			continue
		}
		items = append(items, ModelMarketItem{
			ModelName:       p.ModelName,
			Vendor:          v,
			InputPrice:      p.InputPrice,
			OutputPrice:     p.OutputPrice,
			CachedPrice:     p.CachedPrice,
			PerRequestPrice: p.PerRequestPrice,
			BillingType:     p.BillingType,
		})
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    items,
	})
}

func AddModelPrice(c *gin.Context) {
	var price model.ModelPrice
	if err := c.ShouldBindJSON(&price); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "无效的请求参数",
		})
		return
	}
	price.Id = 0
	if price.ModelName == "" {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "模型名称不能为空",
		})
		return
	}
	if price.BillingType == "" {
		price.BillingType = model.BillingTypeToken
	}
	if err := price.Insert(); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}
	model.InitModelPriceCache()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
	})
}

func UpdateModelPrice(c *gin.Context) {
	var price model.ModelPrice
	if err := c.ShouldBindJSON(&price); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "无效的请求参数",
		})
		return
	}
	if price.Id == 0 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "ID不能为空",
		})
		return
	}
	if err := price.Update(); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}
	model.InitModelPriceCache()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
	})
}

func DeleteModelPrice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "无效的ID",
		})
		return
	}
	if err := model.DeleteModelPriceById(id); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}
	model.InitModelPriceCache()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
	})
}

func GetAllGroupPrices(c *gin.Context) {
	prices, err := model.GetAllGroupPrices()
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
		"data":    prices,
	})
}

func AddGroupPrice(c *gin.Context) {
	var price model.GroupPrice
	if err := c.ShouldBindJSON(&price); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "无效的请求参数",
		})
		return
	}
	price.Id = 0
	if price.GroupName == "" {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "分组名称不能为空",
		})
		return
	}
	if price.Discount == 0 {
		price.Discount = 1.0
	}
	if err := price.Insert(); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}
	model.InitGroupPriceCache()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
	})
}

func UpdateGroupPrice(c *gin.Context) {
	var price model.GroupPrice
	if err := c.ShouldBindJSON(&price); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "无效的请求参数",
		})
		return
	}
	if price.Id == 0 {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "ID不能为空",
		})
		return
	}
	if err := price.Update(); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}
	model.InitGroupPriceCache()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
	})
}

func DeleteGroupPrice(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": "无效的ID",
		})
		return
	}
	if err := model.DeleteGroupPriceById(id); err != nil {
		c.JSON(http.StatusOK, gin.H{
			"success": false,
			"message": err.Error(),
		})
		return
	}
	model.InitGroupPriceCache()
	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"message": "",
	})
}