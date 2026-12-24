package migrations

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const ID0032 = "0032_access_key_cost_limit_period_start"

const accessKeyCostLimitPeriodStartCheck0032 = "chk_ak_cost_rule_period_start"

// Up0032 为周期费用额度增加可选的固定周期开始时间（UTC 毫秒）。
// 默认值 0 保持既有行为：周期由首次获准请求触发。
func Up0032(db *gorm.DB) error {
	if err := ValidateRecoverable0032(db); err != nil {
		return err
	}
	if !db.Migrator().HasColumn("access_key_cost_limit_rules", "period_start_at_ms") {
		if err := db.Exec(
			"ALTER TABLE ? ADD COLUMN period_start_at_ms BIGINT NOT NULL DEFAULT 0 CONSTRAINT chk_ak_cost_rule_period_start CHECK ((kind = 'total' AND period_start_at_ms = 0) OR (kind = 'periodic' AND period_start_at_ms BETWEEN 0 AND 253402300799000))",
			clause.Table{Name: "access_key_cost_limit_rules"},
		).Error; err != nil {
			return fmt.Errorf("add access key cost limit period start: %w", err)
		}
	}
	return Validate0032(db)
}

func ValidateRecoverable0032(db *gorm.DB) error {
	switch db.Dialector.Name() {
	case "sqlite", "mysql", "postgres":
	default:
		return fmt.Errorf("unsupported access key cost limit period start migration driver %q", db.Dialector.Name())
	}
	if !db.Migrator().HasTable("access_key_cost_limit_rules") {
		return fmt.Errorf("access_key_cost_limit_rules table is missing")
	}
	if db.Migrator().HasColumn("access_key_cost_limit_rules", "period_start_at_ms") {
		return Validate0032(db)
	}
	return nil
}

func Validate0032(db *gorm.DB) error {
	columns, err := db.Migrator().ColumnTypes("access_key_cost_limit_rules")
	if err != nil {
		return err
	}
	found := false
	for _, column := range columns {
		if column.Name() != "period_start_at_ms" {
			continue
		}
		found = true
		kind := strings.ToLower(column.DatabaseTypeName())
		if !strings.Contains(kind, "int") {
			return fmt.Errorf("access key cost limit period start must be integer")
		}
		if nullable, known := column.Nullable(); !known || nullable {
			return fmt.Errorf("access key cost limit period start must not be nullable")
		}
		value, known := column.DefaultValue()
		// SQLite 的驱动会把 DEFAULT 后的列约束一并返回，这里只取第一个取值。
		value = strings.ToLower(strings.Trim(strings.SplitN(value, "::", 2)[0], "'\"() "))
		if fields := strings.Fields(value); len(fields) > 0 {
			value = fields[0]
		}
		if !known || value != "0" {
			return fmt.Errorf("access key cost limit period start must default to zero")
		}
		break
	}
	if !found {
		return fmt.Errorf("access key cost limit period start is missing")
	}
	var invalid int64
	if err := db.Table("access_key_cost_limit_rules").
		Where("period_start_at_ms < 0 OR period_start_at_ms > 253402300799000 OR (kind = 'total' AND period_start_at_ms <> 0)").
		Count(&invalid).Error; err != nil {
		return err
	}
	if invalid != 0 {
		return fmt.Errorf("invalid persisted access key cost limit period starts")
	}
	if !db.Migrator().HasConstraint("access_key_cost_limit_rules", accessKeyCostLimitPeriodStartCheck0032) {
		return fmt.Errorf("access key cost limit period start constraint is missing")
	}
	return nil
}
