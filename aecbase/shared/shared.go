package shared

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"
)

// CamaSeperated seperate the string with a comma and return array of int or error
func CamaSeperated(input string) ([]int, error) {
	var resp []int
	datas := strings.Split(input, ",")
	for _, data := range datas {
		if data == "" {
			continue
		}
		temp, err := strconv.Atoi(data)
		if err != nil {
			return nil, err
		}
		resp = append(resp, temp)
	}

	return resp, nil
}

// GenerateCode generate unique code
func GenerateCode() string {
	rand.Seed(time.Now().UnixNano())
	chars := []rune("0123456789")
	length := 8
	var b strings.Builder
	for i := 0; i < length; i++ {
		b.WriteRune(chars[rand.Intn(len(chars))])
	}
	return b.String()
}

// ReplaceArabicCharacters replace persian with arabic characters in some case
func ReplaceArabicCharacters(str string) string {
	str = strings.ReplaceAll(str, "ی", "ي")
	return str
}

// ReplacePersianCharacters replace arabic with persian characters in some case
func ReplacePersianCharacters(str string) string {
	str = strings.ReplaceAll(str, "ي", "ی")
	str = strings.ReplaceAll(str, "ك", "ک")

	return str
}

// DurationToString takes a duration in seconds and returns a formatted string including days.
func DurationToString(du float64) string {
	duration := int(du)
	days := duration / (3600 * 24)
	hours := (duration % (3600 * 24)) / 3600
	minutes := (duration % 3600) / 60
	seconds := duration % 60
	output := ""

	if days > 0 {
		output += fmt.Sprintf("%dروز و ", days)
	}

	if hours > 0 {
		output += fmt.Sprintf("%dساعت و ", hours)
	}

	if minutes > 0 {
		output += fmt.Sprintf("%dدقیقه و ", minutes)
	}

	if seconds > 0 {
		output += fmt.Sprintf("%dثانیه", seconds)
	}
	return output
}

// DurationToDate takes a duration in seconds and returns a formatted string including hours.
func DurationToDate(du float64) string {
	hours := int(du) / 3600
	minutes := int(du) % 3600 / 60
	seconds := int(du) % 60
	return fmt.Sprintf("%02d:%02d:%02d", hours, minutes, seconds)
}
