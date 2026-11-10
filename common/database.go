package common

import (
	"github.com/perryles/one-api-next/common/env"
)

var UsingSQLite = false
var UsingPostgreSQL = false
var UsingMySQL = false

// SQLitePath 为未设置 SQL_DSN / SQLITE_PATH 时的默认 SQLite 文件名。
// 版本: v0.0.25
// 日期: 2026-11-10
// 注意：默认名由 one-api-pro.db 更名为 one-api-next.db（品牌统一）。
// 旧默认路径的存量部署升级后请将数据库文件改名，或显式设置 SQLITE_PATH 指向原文件，
// 否则首次启动会按新文件名新建空库。
var SQLitePath = "one-api-next.db"
var SQLiteBusyTimeout = env.Int("SQLITE_BUSY_TIMEOUT", 3000)
