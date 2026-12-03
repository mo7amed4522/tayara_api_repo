package task

import (
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/mo7amed4522/tayara_api/global"
	"gorm.io/gorm"
)

// safeIdentifier guards the few identifiers that cannot be bound as SQL parameters (table and
// column names come from config.yaml, so they are validated before interpolation).
var safeIdentifier = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

//@author: [mo7amed4522](https://github.com/mo7amed4522)
//@function: ClearTable
//@description: Clear database table data using the `Timer.detail` list from config.yaml
//@param: db(Database Objects) *gorm.DB
//@return: error

func ClearTable(db *gorm.DB) error {
	if db == nil {
		return errors.New("db Cannot be empty")
	}
	for _, detail := range global.GVA_CONFIG.Timer.Detail {
		if detail.TableName == "" || detail.CompareField == "" || detail.Interval <= 0 {
			continue
		}
		if !safeIdentifier.MatchString(detail.TableName) || !safeIdentifier.MatchString(detail.CompareField) {
			return fmt.Errorf("invalid cleanup identifier: %s.%s", detail.TableName, detail.CompareField)
		}
		cutoff := time.Now().Add(-time.Duration(detail.Interval) * 24 * time.Hour)
		err := db.Exec(fmt.Sprintf("DELETE FROM %s WHERE %s < ?", detail.TableName, detail.CompareField), cutoff).Error
		if err != nil {
			return err
		}
	}
	return nil
}
