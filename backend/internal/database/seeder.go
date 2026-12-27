package database

import (
	_ "embed"
	"encoding/json"
	"os"
	"time"
	"training-scheduler/internal/models"

	"gorm.io/gorm"
)

//go:embed menu_config.json
var menuConfigJSON []byte

const PlanContent = `【Gitで始めるバージョン管理 研修計画（計3日間）】
1日目：Git基本操作（完了！✅）
- リポジトリの作成、クローン、add, commit, pushの練習。
- ターミナルでの基本的なコマンド操作を体に覚え込ませる。

2日目：ブランチ管理・コンフリクト解消（完了！✅）
- ブランチの作成、切り替え、マージ（Fast-Forward / 3-way）。
- わざと競合を発生させ、競合マーカーを読み解いて手動で解消する。

3日目：GitHub Flowの実践（月曜日予定・進行中）
- Pull Request of 作成、レビュワーからの指摘修正。
- 本番用 main ブランチへのマージとローカルへのプル。`

const Report1Content = `本日から研修がスタートしました！
初日はGitの基本操作（リポジトリの作成、クローン、コミット、プッシュ）を学びました。
コマンドラインでの操作に少し慣れていない部分があり、プッシュの宛先設定でエラーが出ましたが、先輩にアドバイスをもらって無事にGitHub上に反映させることができました！
明日も集中して取り組みます。`

const Report2Content = `今日はGit研修の2日目でした。
ブランチを使ったマージ作業と、コンフリクト（競合）の解消を実践しました。
複数人で同じファイルを編集したときに競合が起きる仕組みがよく理解できました。
最初はマージ競合の画面に焦りましたが、差分を比較して手動で修正できるようになり、少し自信がつきました！
月曜日はGitHub上のPull Requestを用いたチーム開発フローを体験します。`

// GetMenuConfigPath resolves the path of menu_config.json depending on whether it runs in the project root or the backend directory
func GetMenuConfigPath() string {
	if _, err := os.Stat("backend/internal/database/menu_config.json"); err == nil {
		return "backend/internal/database/menu_config.json"
	}
	return "internal/database/menu_config.json"
}

// GetDatabasePath resolves the DB path.
// Precedence: environment variable DB_PATH > run in the project root > run in the backend directory
func GetDatabasePath() string {
	if path := os.Getenv("DB_PATH"); path != "" {
		return path
	}
	if _, err := os.Stat("backend/internal/database/menu_config.json"); err == nil {
		return "backend/instance/database.db"
	}
	return "instance/database.db"
}

// SeedMenus syncs the DB, preferring the external JSON file and falling back to the embedded data
func SeedMenus(db *gorm.DB) error {
	var menuItems []models.Menu
	var data []byte

	// 1. Look for the external file
	externalPath := GetMenuConfigPath()
	externalData, err := os.ReadFile(externalPath)

	if err == nil {
		data = externalData
	} else {
		data = menuConfigJSON
	}

	if err := json.Unmarshal(data, &menuItems); err != nil {
		return err
	}

	// --- Deletion ---
	// Build the list of IDs in the JSON
	var jsonIDs []uint
	for _, item := range menuItems {
		jsonIDs = append(jsonIDs, item.ID)
	}

	// Delete menus whose ID is not in the JSON from the DB
	if err := db.Where("id NOT IN ?", jsonIDs).Delete(&models.Menu{}).Error; err != nil {
		return err
	}
	// --------------------------------

	// Update existing data or create new (upsert)
	for _, item := range menuItems {
		var existing models.Menu
		if err := db.Limit(1).Find(&existing, item.ID).Error; err != nil {
			return err
		}

		if existing.ID == 0 {
			if err := db.Create(&item).Error; err != nil {
				return err
			}
		} else {
			// If the ID already exists, update all fields with the content of the JSON
			if err := db.Save(&item).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

// SeedDemoData empties the database and reinserts dummy demo data based on the current date and time
func SeedDemoData(db *gorm.DB) error {
	// Delete all records of the tables
	db.Exec("DELETE FROM plans")
	db.Exec("DELETE FROM reports")
	db.Exec("DELETE FROM progresses")
	db.Exec("DELETE FROM users")
	db.Exec("DELETE FROM menus")

	// Seed the menus
	if err := SeedMenus(db); err != nil {
		return err
	}

	// Create the demo user (🐶)
	demoUser := models.User{ID: 1, Emoji: "🐶", Initial: "DM"}
	if err := db.Create(&demoUser).Error; err != nil {
		return err
	}

	// Calculate dates dynamically (3 days ago, 2 days ago)
	today := time.Now().Local()
	format := "2006-01-02"
	dayMinus3 := today.AddDate(0, 0, -3).Format(format)
	dayMinus2 := today.AddDate(0, 0, -2).Format(format)

	// Create the demo training plan
	demoPlan := models.Plan{
		ID:      1,
		UserID:  1,
		MenuID:  1,
		Content: PlanContent,
	}
	if err := db.Create(&demoPlan).Error; err != nil {
		return err
	}

	// Create the demo daily reports (2 days)
	report1 := models.Report{
		ID:      1,
		UserID:  1,
		Date:    dayMinus3,
		Content: Report1Content,
	}
	report2 := models.Report{
		ID:      2,
		UserID:  1,
		Date:    dayMinus2,
		Content: Report2Content,
	}
	if err := db.Create(&report1).Error; err != nil {
		return err
	}
	if err := db.Create(&report2).Error; err != nil {
		return err
	}

	// Create the demo progress data
	demoProgress := models.Progress{
		ID:          1,
		UserID:      1,
		MenuID:      1,
		StartDate:   dayMinus3,
		TargetDays:  3,
		OffsetDays:  3.0,
		StatusMemo:  "2日目まで順調に完了。月曜日に最終日のGitHub Flowを実施して修了予定です。",
		IsCompleted: false,
	}
	if err := db.Create(&demoProgress).Error; err != nil {
		return err
	}

	return nil
}

// HasDemoDrift checks whether the current state of the database has changed from the initial demo state
func HasDemoDrift(db *gorm.DB) bool {
	var userCount int64
	var planCount int64
	var reportCount int64
	var progressCount int64
	var menuCount int64

	db.Model(&models.User{}).Count(&userCount)
	db.Model(&models.Plan{}).Count(&planCount)
	db.Model(&models.Report{}).Count(&reportCount)
	db.Model(&models.Progress{}).Count(&progressCount)
	db.Model(&models.Menu{}).Count(&menuCount)

	// Calculate the expected number of menus in menu_config.json (or the embedded data)
	var menuItems []models.Menu
	var data []byte
	externalPath := GetMenuConfigPath()
	if externalData, err := os.ReadFile(externalPath); err == nil {
		data = externalData
	} else {
		data = menuConfigJSON
	}
	_ = json.Unmarshal(data, &menuItems)
	expectedMenuCount := int64(len(menuItems))

	if userCount != 1 || planCount != 1 || reportCount != 2 || progressCount != 1 || menuCount != expectedMenuCount {
		return true
	}

	var user models.User
	if err := db.Limit(1).Find(&user).Error; err != nil || user.ID == 0 || user.Emoji != "🐶" || user.Initial != "DM" {
		return true
	}

	var plan models.Plan
	if err := db.Limit(1).Find(&plan).Error; err != nil || plan.ID == 0 || plan.UserID != 1 || plan.MenuID != 1 || plan.Content != PlanContent {
		return true
	}

	var progress models.Progress
	if err := db.Limit(1).Find(&progress).Error; err != nil ||
		progress.ID == 0 ||
		progress.UserID != 1 ||
		progress.MenuID != 1 ||
		progress.TargetDays != 3 ||
		progress.OffsetDays != 3.0 ||
		progress.StatusMemo != "2日目まで順調に完了。月曜日に最終日のGitHub Flowを実施して修了予定です。" ||
		progress.IsCompleted {
		return true
	}

	today := time.Now().Local()
	format := "2006-01-02"
	dayMinus3 := today.AddDate(0, 0, -3).Format(format)
	dayMinus2 := today.AddDate(0, 0, -2).Format(format)

	var r1 models.Report
	if err := db.Where("date = ?", dayMinus3).Limit(1).Find(&r1).Error; err != nil || r1.ID == 0 || r1.Content != Report1Content {
		return true
	}
	var r2 models.Report
	if err := db.Where("date = ?", dayMinus2).Limit(1).Find(&r2).Error; err != nil || r2.ID == 0 || r2.Content != Report2Content {
		return true
	}

	return false
}
