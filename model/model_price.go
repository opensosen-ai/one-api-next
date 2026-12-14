package model

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/perryles/one-api-next/common"
	"github.com/perryles/one-api-next/common/helper"
	"github.com/perryles/one-api-next/common/logger"
	"gorm.io/gorm/clause"
)

type ModelPrice struct {
	Id             uint    `gorm:"primaryKey;autoIncrement" json:"id"`
	ModelName      string  `gorm:"type:varchar(100);uniqueIndex;not null" json:"model_name"`
	InputPrice      float64 `gorm:"type:decimal(16,6);default:0;not null" json:"input_price"`
	OutputPrice     float64 `gorm:"type:decimal(16,6);default:0;not null" json:"output_price"`
	CachedPrice     float64 `gorm:"type:decimal(16,6);default:0;not null" json:"cached_price"`
	PerRequestPrice float64 `gorm:"type:decimal(16,6);default:0;not null" json:"per_request_price"`
	BillingType    string  `gorm:"type:varchar(20);default:'token';not null" json:"billing_type"`
	Enabled        bool    `gorm:"default:true;not null" json:"enabled"`
	CreatedAt      int64   `json:"created_at" gorm:"bigint;default:0"`
	UpdatedAt      int64   `json:"updated_at" gorm:"bigint;default:0"`
}

type GroupPrice struct {
	Id        uint    `gorm:"primaryKey;autoIncrement" json:"id"`
	GroupName string  `gorm:"type:varchar(32);uniqueIndex:idx_group_model;not null" json:"group_name"`
	ModelName string  `gorm:"type:varchar(100);uniqueIndex:idx_group_model;default:'';not null" json:"model_name"`
	Discount  float64 `gorm:"type:decimal(10,4);default:1;not null" json:"discount"`
	CreatedAt int64   `json:"created_at" gorm:"bigint;default:0"`
	UpdatedAt int64   `json:"updated_at" gorm:"bigint;default:0"`
}

var modelPriceCache sync.RWMutex
var modelPriceMap map[string]*ModelPrice
var groupPriceCache sync.RWMutex
var groupPriceMap map[string]map[string]float64

var ModelPriceCacheSeconds = 300

func InitModelPriceCache() {
	modelPriceCache.Lock()
	defer modelPriceCache.Unlock()
	var prices []*ModelPrice
	if err := DB.Where("enabled = ?", true).Find(&prices).Error; err != nil {
		logger.SysError("failed to load model prices: " + err.Error())
		return
	}
	modelPriceMap = make(map[string]*ModelPrice)
	for _, p := range prices {
		modelPriceMap[p.ModelName] = p
	}
}

func InitGroupPriceCache() {
	groupPriceCache.Lock()
	defer groupPriceCache.Unlock()
	var prices []*GroupPrice
	if err := DB.Find(&prices).Error; err != nil {
		logger.SysError("failed to load group prices: " + err.Error())
		return
	}
	groupPriceMap = make(map[string]map[string]float64)
	for _, p := range prices {
		if groupPriceMap[p.GroupName] == nil {
			groupPriceMap[p.GroupName] = make(map[string]float64)
		}
		groupPriceMap[p.GroupName][p.ModelName] = p.Discount
	}
}

func SyncModelPriceCache(frequency int) {
	for {
		time.Sleep(time.Duration(frequency) * time.Second)
		logger.SysLog("syncing model prices from database")
		InitModelPriceCache()
	}
}

func SyncGroupPriceCache(frequency int) {
	for {
		time.Sleep(time.Duration(frequency) * time.Second)
		logger.SysLog("syncing group prices from database")
		InitGroupPriceCache()
	}
}

func GetModelPrice(modelName string) (*ModelPrice, bool) {
	modelPriceCache.RLock()
	defer modelPriceCache.RUnlock()
	if modelPriceMap == nil {
		return nil, false
	}
	p, ok := modelPriceMap[modelName]
	return p, ok
}

func GetGroupDiscount(groupName string, modelName string) float64 {
	groupPriceCache.RLock()
	defer groupPriceCache.RUnlock()
	if groupPriceMap == nil {
		return 1.0
	}
	groupModels, ok := groupPriceMap[groupName]
	if !ok {
		return 1.0
	}
	if discount, ok := groupModels[modelName]; ok {
		return discount
	}
	if discount, ok := groupModels[""]; ok {
		return discount
	}
	return 1.0
}

func GetAllModelPrices() ([]*ModelPrice, error) {
	var prices []*ModelPrice
	err := DB.Order("model_name asc").Find(&prices).Error
	return prices, err
}

func GetAllGroupPrices() ([]*GroupPrice, error) {
	var prices []*GroupPrice
	err := DB.Order("group_name asc, model_name asc").Find(&prices).Error
	return prices, err
}

func (p *ModelPrice) Insert() error {
	p.CreatedAt = helper.GetTimestamp()
	p.UpdatedAt = helper.GetTimestamp()
	// Insert 是「新增」语义：无论调用方是否在 struct 上预置了 Id，都强制走主键自增。
	// 防御性兜底：避免前端/其他调用方把编辑态的旧 id 误传到 Insert() 时撞主键冲突。
	p.Id = 0
	return DB.Create(p).Error
}

func (p *ModelPrice) Update() error {
	p.UpdatedAt = helper.GetTimestamp()
	return DB.Model(p).Select("input_price", "output_price", "cached_price",
		"per_request_price", "billing_type", "enabled", "updated_at").Updates(p).Error
}

func DeleteModelPriceById(id int) error {
	// 先查询再删除，确保 GORM 回调能取到正确的 Id
	var mp ModelPrice
	if err := DB.First(&mp, "id = ?", id).Error; err != nil {
		return err
	}
	return DB.Delete(&mp).Error
}

func (p *GroupPrice) Insert() error {
	p.CreatedAt = helper.GetTimestamp()
	p.UpdatedAt = helper.GetTimestamp()
	// Insert 是「新增」语义：无论调用方是否在 struct 上预置了 Id，都强制走主键自增。
	// 防御性兜底：避免前端/其他调用方把编辑态的旧 id 误传到 Insert() 时撞主键冲突。
	p.Id = 0
	return DB.Create(p).Error
}

func (p *GroupPrice) Update() error {
	p.UpdatedAt = helper.GetTimestamp()
	return DB.Model(p).Select("discount", "updated_at").Updates(p).Error
}

func DeleteGroupPriceById(id int) error {
	// 先查询再删除，确保 GORM 回调能取到正确的 Id
	var gp GroupPrice
	if err := DB.First(&gp, "id = ?", id).Error; err != nil {
		return err
	}
	return DB.Delete(&gp).Error
}

func GetGroupNames() []string {
	groupPriceCache.RLock()
	defer groupPriceCache.RUnlock()
	names := make([]string, 0, len(groupPriceMap))
	for name := range groupPriceMap {
		names = append(names, name)
	}
	return names
}

var defaultGroupPrices = []GroupPrice{
	{GroupName: "default", ModelName: "", Discount: 1.0},
	{GroupName: "vip", ModelName: "", Discount: 1.0},
	{GroupName: "svip", ModelName: "", Discount: 1.0},
}

// InitDefaultPrices 初始化默认分组折扣。
// 模型定价不再预置：新部署的 model_prices 表为空，由管理员在「模型定价」页自行录入。
//
// 版本: v0.0.25
// 日期: 2026-12-14
func InitDefaultPrices() error {
	var groupCount int64
	DB.Model(&GroupPrice{}).Count(&groupCount)
	if groupCount > 0 {
		return nil
	}
	logger.SysLog("initializing default group prices...")
	for i := range defaultGroupPrices {
		p := defaultGroupPrices[i]
		p.CreatedAt = helper.GetTimestamp()
		p.UpdatedAt = helper.GetTimestamp()
		if err := DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&p).Error; err != nil {
			logger.SysError("failed to insert default group price: " + err.Error())
		}
	}
	return nil
}

func ModelPrice2JSONString() string {
	modelPriceCache.RLock()
	defer modelPriceCache.RUnlock()
	if modelPriceMap == nil {
		return "{}"
	}
	jsonBytes, err := json.Marshal(modelPriceMap)
	if err != nil {
		logger.SysError("error marshalling model price map: " + err.Error())
		return "{}"
	}
	return string(jsonBytes)
}

func GroupPrice2JSONString() string {
	groupPriceCache.RLock()
	defer groupPriceCache.RUnlock()
	if groupPriceMap == nil {
		return "{}"
	}
	jsonBytes, err := json.Marshal(groupPriceMap)
	if err != nil {
		logger.SysError("error marshalling group price map: " + err.Error())
		return "{}"
	}
	return string(jsonBytes)
}

func CacheGetModelPrice(modelName string) (*ModelPrice, error) {
	if common.RedisEnabled {
		return cacheGetModelPriceRedis(modelName)
	}
	return cacheGetModelPriceDB(modelName)
}

func cacheGetModelPriceRedis(modelName string) (*ModelPrice, error) {
	key := fmt.Sprintf("model_price:%s", modelName)
	data, err := common.RedisGet(key)
	if err == nil && data != "" {
		var p ModelPrice
		if jsonErr := json.Unmarshal([]byte(data), &p); jsonErr == nil {
			return &p, nil
		}
	}
	p, dbErr := cacheGetModelPriceDB(modelName)
	if dbErr != nil {
		return nil, dbErr
	}
	jsonBytes, _ := json.Marshal(p)
	_ = common.RedisSet(key, string(jsonBytes), time.Duration(ModelPriceCacheSeconds)*time.Second)
	return p, nil
}

func cacheGetModelPriceDB(modelName string) (*ModelPrice, error) {
	var p ModelPrice
	err := DB.Where("model_name = ? AND enabled = ?", modelName, true).First(&p).Error
	return &p, err
}

func CacheGetGroupPrice(groupName string, modelName string) (*GroupPrice, error) {
	if common.RedisEnabled {
		return cacheGetGroupPriceRedis(groupName, modelName)
	}
	return cacheGetGroupPriceDB(groupName, modelName)
}

func cacheGetGroupPriceRedis(groupName string, modelName string) (*GroupPrice, error) {
	key := fmt.Sprintf("group_price:%s:%s", groupName, modelName)
	data, err := common.RedisGet(key)
	if err == nil && data != "" {
		var p GroupPrice
		if jsonErr := json.Unmarshal([]byte(data), &p); jsonErr == nil {
			return &p, nil
		}
	}
	p, dbErr := cacheGetGroupPriceDB(groupName, modelName)
	if dbErr != nil {
		return nil, dbErr
	}
	jsonBytes, _ := json.Marshal(p)
	_ = common.RedisSet(key, string(jsonBytes), time.Duration(ModelPriceCacheSeconds)*time.Second)
	return p, nil
}

func cacheGetGroupPriceDB(groupName string, modelName string) (*GroupPrice, error) {
	var p GroupPrice
	groupCol := "`group_name`"
	modelCol := "`model_name`"
	if common.UsingPostgreSQL {
		groupCol = `"group_name"`
		modelCol = `"model_name"`
	}
	err := DB.Where(groupCol+" = ? AND "+modelCol+" = ?", groupName, modelName).First(&p).Error
	if err != nil {
		if common.UsingPostgreSQL {
			groupCol = `"group_name"`
		}
		err = DB.Where(groupCol+" = ? AND model_name = ?", groupName, "").First(&p).Error
	}
	return &p, err
}

func FindModelPriceByPattern(modelName string) *ModelPrice {
	modelPriceCache.RLock()
	defer modelPriceCache.RUnlock()
	if modelPriceMap == nil {
		return nil
	}
	if p, ok := modelPriceMap[modelName]; ok {
		return p
	}
	for pattern, p := range modelPriceMap {
		if strings.Contains(modelName, pattern) {
			return p
		}
	}
	return nil
}

func GetModelPriceCacheForTest() *sync.RWMutex {
	return &modelPriceCache
}

func SetModelPriceMapForTest(m map[string]*ModelPrice) {
	modelPriceMap = m
}

func GetGroupPriceCacheForTest() *sync.RWMutex {
	return &groupPriceCache
}

func SetGroupPriceMapForTest(m map[string]map[string]float64) {
	groupPriceMap = m
}