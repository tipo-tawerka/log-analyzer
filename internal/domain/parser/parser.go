// Package parser парсит строки логов NGINX.
package parser

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// LogLineData представляет распарсенные данные одной строки лога NGINX.
type LogLineData struct {
	RemoteAddr    string
	RemoteUser    string
	TimeLocal     time.Time
	Resource      string
	Method        string
	Protocol      string
	Status        int
	BodyBytesSent int
	HttpReferer   string
	HttpUserAgent string
}

// ParseLogLine парсит строку лога NGINX и возвращает структурированные данные.
// Ожидает формат: '$remote_addr - $remote_user [$time_local] "$request" $status $body_bytes_sent "$http_referer" "$http_user_agent"'
func ParseLogLine(line string) (*LogLineData, error) {
	var data LogLineData
	line = strings.TrimSpace(line)
	re := regexp.MustCompile(`^(\S+) - (\S+) \[([^\]]+)\] "(\S+) (\S+) (\S+)" (\d+) (\d+) "([^"]*)" "([^"]*)"$`)
	matches := re.FindStringSubmatch(line)
	if matches == nil {
		return nil, fmt.Errorf("неверный формат строки лога: %s", line)
	}

	data.RemoteAddr = matches[1]
	data.RemoteUser = matches[2]
	logTime := matches[3]
	data.Method = matches[4]
	data.Resource = matches[5]
	data.Protocol = matches[6]
	status, err := strconv.Atoi(matches[7])
	if err != nil {
		return nil, fmt.Errorf("некорректный статус код: %s", matches[7])
	}
	data.Status = status
	bodyBytes, err := strconv.Atoi(matches[8])
	if err != nil {
		return nil, fmt.Errorf("некорректный размер ответа: %s", matches[8])
	}
	data.BodyBytesSent = bodyBytes
	data.HttpReferer = matches[9]
	data.HttpUserAgent = matches[10]

	err = data.parseTime(logTime)
	if err != nil {
		return nil, err
	}
	return &data, nil
}

const timeFormat = "2/Jan/2006:15:04:05 -0700"

// parseTime парсит время из лога в формате "2/Jan/2006:15:04:05 -0700".
func (data *LogLineData) parseTime(logTime string) error {
	parsedTime, err := time.Parse(timeFormat, logTime)
	if err != nil {
		return fmt.Errorf("invalid log format: %s", err)
	}
	data.TimeLocal = parsedTime
	return nil
}
