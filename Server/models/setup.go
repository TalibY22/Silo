package models

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"golang.org/x/crypto/bcrypt"
)

var DB *gorm.DB

func OpendDB() {
	dbPath := os.Getenv("SILO_DB_PATH")
	if dbPath == "" {
		dbPath = "logs.db"
	}
	if dir := filepath.Dir(dbPath); dir != "." && dir != "" {
		_ = os.MkdirAll(dir, os.ModePerm)
	}

	dsn := dbPath + "?_journal_mode=WAL&_busy_timeout=5000"
	database, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		fmt.Printf("Database not working: %v\n", err)
		return
	}

	err = database.AutoMigrate(
		&Log{},
		&Command{},
		&CommandExecution{},
		&Output{},
		&Agent{},
		&Files{},
		&Alert{},
		&DetectionRule{},
		&QuarantineItem{},
		&User{},
		&AuditLog{},
		&ScheduledJob{},
		&Playbook{},
		&MalwareHash{},
		&AllowedUSB{},
	)
	if err != nil {
		fmt.Printf("Migration error: %v\n", err)
	}

	DB = database
	seedDefaultRules()
	seedAdminUser()
	go startLogRetentionJob()
}

func seedAdminUser() {
	var count int64
	DB.Model(&User{}).Count(&count)
	if count > 0 {
		return
	}
	adminUser := os.Getenv("SILO_ADMIN_USER")
	if adminUser == "" {
		adminUser = "admin"
	}
	adminPass := os.Getenv("SILO_ADMIN_PASS")
	if adminPass == "" {
		adminPass = "admin123"
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(adminPass), bcrypt.DefaultCost)
	if err != nil {
		return
	}
	DB.Create(&User{
		Username:     adminUser,
		PasswordHash: string(hash),
		Role:         "admin",
	})
}

func startLogRetentionJob() {
	days := 14
	if v := os.Getenv("SILO_LOG_RETENTION_DAYS"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			days = parsed
		}
	}

	prune := func() {
		cutoff := time.Now().AddDate(0, 0, -days).Format(time.RFC3339)
		DB.Where("severity = ? AND timestamp < ?", "low", cutoff).Delete(&Log{})
	}

	prune()
	ticker := time.NewTicker(6 * time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		prune()
	}
}

func seedDefaultRules() {
	var count int64
	DB.Model(&DetectionRule{}).Count(&count)
	if count > 0 {
		return
	}

	defaults := []DetectionRule{
		{
			RuleCode:      "SILO-001",
			Name:          "Suspicious Process Execution",
			Description:   "Detects known offensive security tools or suspicious process names",
			EventPattern:  "suspicious_process",
			DetailPattern: "",
			Severity:      "critical",
			MitreID:       "T1059",
			Enabled:       true,
		},
		{
			RuleCode:      "SILO-002",
			Name:          "Suspicious Command Line Pattern",
			Description:   "Detects encoded payloads, reverse shells, or download cradles in command lines",
			EventPattern:  "suspicious_commandline",
			DetailPattern: "",
			Severity:      "high",
			MitreID:       "T1059.004",
			Enabled:       true,
		},
		{
			RuleCode:      "SILO-003",
			Name:          "Critical System File Modification",
			Description:   "Detects changes to /etc/passwd, /etc/shadow, sudoers, or SSH authorized_keys",
			EventPattern:  "file_event",
			DetailPattern: "/etc/",
			Severity:      "high",
			MitreID:       "T1098.004",
			Enabled:       true,
		},
		{
			RuleCode:      "SILO-004",
			Name:          "Persistence Mechanism Modified",
			Description:   "Detects modifications to systemd units, cron jobs, or shell startup scripts",
			EventPattern:  "persistence_change",
			DetailPattern: "",
			Severity:      "high",
			MitreID:       "T1543.002",
			Enabled:       true,
		},
		{
			RuleCode:      "SILO-005",
			Name:          "Suspicious DNS Query / DGA",
			Description:   "Detects queries to high-risk TLDs, paste sites, or DGA-like domains",
			EventPattern:  "suspicious_dns_query",
			DetailPattern: "",
			Severity:      "medium",
			MitreID:       "T1071.004",
			Enabled:       true,
		},
		{
			RuleCode:      "SILO-006",
			Name:          "Execution from Temporary Directory",
			Description:   "Detects processes launched from /tmp or /dev/shm",
			EventPattern:  "process_created",
			DetailPattern: "/tmp/",
			Severity:      "high",
			MitreID:       "T1204",
			Enabled:       true,
		},
		{
			RuleCode:      "SILO-007",
			Name:          "USB Storage Connected",
			Description:   "Alerts when removable USB storage media is attached to an endpoint",
			EventPattern:  "usb_storage_connected",
			DetailPattern: "",
			Severity:      "medium",
			MitreID:       "T1091",
			Enabled:       true,
		},
	}

	for _, rule := range defaults {
		DB.Create(&rule)
	}
}
