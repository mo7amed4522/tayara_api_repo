package cache

import (
	"fmt"
	"reflect"
)

type CostEstimator interface {
	EstimateCost(v interface{}) int64
}

type DefaultCostEstimator struct{}

func (d *DefaultCostEstimator) EstimateCost(v interface{}) int64 {
	if v == nil {
		return 8
	}
	rv := reflect.ValueOf(v)
	if !rv.IsValid() {
		return 8
	}
	switch rv.Kind() {
	case reflect.String:
		return int64(rv.Len()) + 16
	case reflect.Slice:
		return int64(rv.Len())*int64(rv.Type().Elem().Size()) + 24
	case reflect.Array:
		return int64(rv.Len()) * int64(rv.Type().Elem().Size())
	case reflect.Map:
		return int64(rv.Len()*8 + 100)
	case reflect.Struct:
		total := int64(0)
		for i := 0; i < rv.NumField(); i++ {
			total += d.EstimateCost(rv.Field(i).Interface())
		}
		return total
	case reflect.Ptr:
		return 8
	case reflect.Interface:
		return 8
	case reflect.Chan, reflect.Func, reflect.UnsafePointer:
		return 8
	default:
		switch rv.Kind() {
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return 8
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			return 8
		case reflect.Bool:
			return 1
		case reflect.Float32, reflect.Float64:
			return 8
		case reflect.Complex64, reflect.Complex128:
			return 16
		default:
			return 16
		}
	}
}

// CostOfBytes estimates cost based on byte array
func CostOfBytes(data []byte) int64 {
	if data == nil {
		return 8
	}
	return int64(len(data)) + 24
}

// CostOfString estimates cost of string
func CostOfString(s string) int64 {
	return int64(len(s)) + 16
}

// EstimateResponseSize estimates size of typical API responses
func EstimateResponseSize(resp interface{}) int64 {
	total := float64(0)
	val := reflect.ValueOf(resp)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	if val.Kind() == reflect.Struct {
		for i := 0; i < val.NumField(); i++ {
			f := val.Field(i)
			switch f.Kind() {
			case reflect.Float64:
				total += f.Float()
			case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
				total += float64(f.Int())
			case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
				total += float64(f.Uint())
			default:
				total += 16
			}
		}
	}
	return int64(total)
}

// FormatSize formats bytes to human readable
func FormatSize(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}
