package utils

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"
)

// GenerateID 生成唯一ID
func GenerateID(prefix string) string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return fmt.Sprintf("%s_%s_%d", prefix, hex.EncodeToString(bytes), time.Now().Unix())
}

// ValidateEmail 验证邮箱格式
func ValidateEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

// ValidateEmails 批量验证邮箱格式
func ValidateEmails(emails []string) []string {
	var invalidEmails []string
	for _, email := range emails {
		if !ValidateEmail(email) {
			invalidEmails = append(invalidEmails, email)
		}
	}
	return invalidEmails
}

// ExtractDomain 从邮箱地址提取域名
func ExtractDomain(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return ""
	}
	return strings.ToLower(parts[1])
}

// ExtractDomains 从邮箱列表提取域名列表
func ExtractDomains(emails []string) []string {
	domainMap := make(map[string]bool)
	var domains []string
	
	for _, email := range emails {
		domain := ExtractDomain(email)
		if domain != "" && !domainMap[domain] {
			domainMap[domain] = true
			domains = append(domains, domain)
		}
	}
	
	return domains
}

// IsValidPriority 验证优先级是否有效 (1-5)
func IsValidPriority(priority int) bool {
	return priority >= 1 && priority <= 5
}

// IsValidContentType 验证内容类型是否有效
func IsValidContentType(contentType string) bool {
	validTypes := []string{"html", "text", "plain"}
	for _, validType := range validTypes {
		if strings.ToLower(contentType) == validType {
			return true
		}
	}
	return false
}

// SanitizeString 清理字符串，移除危险字符
func SanitizeString(input string) string {
	// 移除HTML标签
	re := regexp.MustCompile(`<[^>]*>`)
	cleaned := re.ReplaceAllString(input, "")
	
	// 移除SQL注入相关字符
	dangerous := []string{"'", "\"", ";", "--", "/*", "*/", "xp_", "sp_"}
	for _, char := range dangerous {
		cleaned = strings.ReplaceAll(cleaned, char, "")
	}
	
	return strings.TrimSpace(cleaned)
}

// FormatFileSize 格式化文件大小
func FormatFileSize(bytes int64) string {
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

// ParseTimeString 解析时间字符串
func ParseTimeString(timeStr string) (time.Time, error) {
	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04:05Z",
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	
	for _, layout := range layouts {
		if t, err := time.Parse(layout, timeStr); err == nil {
			return t, nil
		}
	}
	
	return time.Time{}, fmt.Errorf("unable to parse time string: %s", timeStr)
}

// FormatDuration 格式化持续时间
func FormatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	if d < time.Hour {
		return fmt.Sprintf("%.1fm", d.Minutes())
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%.1fh", d.Hours())
	}
	return fmt.Sprintf("%.1fd", d.Hours()/24)
}

// InStringSlice 检查字符串是否在切片中
func InStringSlice(str string, slice []string) bool {
	for _, s := range slice {
		if s == str {
			return true
		}
	}
	return false
}

// RemoveDuplicateStrings 移除字符串切片中的重复项
func RemoveDuplicateStrings(slice []string) []string {
	keys := make(map[string]bool)
	var result []string
	
	for _, item := range slice {
		if !keys[item] {
			keys[item] = true
			result = append(result, item)
		}
	}
	
	return result
}

// TruncateString 截断字符串到指定长度
func TruncateString(str string, length int) string {
	if len(str) <= length {
		return str
	}
	return str[:length] + "..."
}

// MaskEmail 掩码邮箱地址
func MaskEmail(email string) string {
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return email
	}
	
	username := parts[0]
	domain := parts[1]
	
	if len(username) <= 2 {
		return email
	}
	
	masked := username[:1] + strings.Repeat("*", len(username)-2) + username[len(username)-1:]
	return masked + "@" + domain
}
