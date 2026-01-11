package db

import (
	"ameato/model"
	"fmt"
	"os"
	"testing"

	"github.com/joho/godotenv"
	"gorm.io/driver/mysql"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func InitTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	err := godotenv.Load("../.env")
	
	isLightTest := os.Getenv("ENV_LightTest") == "true"

	if !isLightTest && err != nil {
		t.Fatalf("failed to load environment variables: %v", err)
	}
	
	var diaclector gorm.Dialector

	if isLightTest {
		// LightTest環境の場合はSQLiteのインメモリDBを使用（pull-requestでの軽量テスト用）
		diaclector = sqlite.Open("file::memory:?cache=shared")
	
	} else {
		// 通常のテスト環境の場合はmariadbを使用
		diaclector = mysql.Open(createTestDsn(os.Getenv("DB_USERNAME"), os.Getenv("DB_PASSWORD"), os.Getenv("DB_TEST_NAME")))
	}

	db, err := gorm.Open(diaclector, &gorm.Config{})

	if err != nil {
		t.Fatalf("failed to connect database: %v", err)
	}

	if err := db.AutoMigrate(&model.Message{}); err != nil {
		t.Fatalf("failed to migrate database: %v", err)
	}

	return db
}

func createTestDsn(username string, password string, dbname string) string {
	return fmt.Sprintf("%s:%s@tcp(localhost:3306)/%s?charset=utf8mb4&parseTime=True&loc=Local", username, password, dbname)
}