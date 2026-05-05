package util

import (
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"strconv" // 添加strconv包
	"sync"
	"time"
)

// SnowflakeCodeGenerator 基于雪花算法生成唯一 code 的工具类
type SnowflakeCodeGenerator struct {
	// 起始时间戳，可自定义，这里使用 2020-01-01 00:00:00 的时间戳
	START_TIMESTAMP int64
	// 机器 ID 所占位数
	WORKER_ID_BITS int64
	// 数据中心 ID 所占位数
	DATACENTER_ID_BITS int64
	// 序列号所占位数
	SEQUENCE_BITS int64
	// 随机数所占位数
	RANDOM_BITS int64

	WORKER_ID_MAX        int64
	DATACENTER_ID_MAX    int64
	SEQUENCE_MASK        int64
	RANDOM_MASK          int64
	WORKER_ID_SHIFT      int64
	DATACENTER_ID_SHIFT  int64
	TIMESTAMP_LEFT_SHIFT int64

	workerID      int64
	datacenterID  int64
	sequence      int64
	lastTimestamp int64
	mutex         sync.Mutex
}

// 单例实例和once
var (
	instance *SnowflakeCodeGenerator
	once     sync.Once
)
var workerID int64 = 0
var datacenterID int64 = 0

// GetInstance 获取单例实例
func GetInstance() *SnowflakeCodeGenerator {
	var err error
	once.Do(func() {
		// 设置默认值
		if workerID == 0 && datacenterID == 0 {
			workerID = 0
			datacenterID = 0
		}
		instance, err = NewSnowflakeCodeGenerator(workerID, datacenterID)
	})
	if err != nil {
		return nil
	}
	return instance
}

// NewSnowflakeCodeGenerator 创建新的雪花算法 code 生成器
func NewSnowflakeCodeGenerator(workerID, datacenterID int64) (*SnowflakeCodeGenerator, error) {
	generator := &SnowflakeCodeGenerator{
		START_TIMESTAMP:    1577836800000, // 2020-01-01 00:00:00
		WORKER_ID_BITS:     5,
		DATACENTER_ID_BITS: 5,
		SEQUENCE_BITS:      12,
		RANDOM_BITS:        4,
	}

	// 计算各种掩码和位移
	generator.WORKER_ID_MAX = -1 ^ (-1 << generator.WORKER_ID_BITS)
	generator.DATACENTER_ID_MAX = -1 ^ (-1 << generator.DATACENTER_ID_BITS)
	generator.SEQUENCE_MASK = -1 ^ (-1 << generator.SEQUENCE_BITS)
	generator.RANDOM_MASK = -1 ^ (-1 << generator.RANDOM_BITS)
	generator.WORKER_ID_SHIFT = generator.SEQUENCE_BITS
	generator.DATACENTER_ID_SHIFT = generator.SEQUENCE_BITS + generator.WORKER_ID_BITS
	generator.TIMESTAMP_LEFT_SHIFT = generator.SEQUENCE_BITS + generator.WORKER_ID_BITS + generator.DATACENTER_ID_BITS + generator.RANDOM_BITS

	// 验证参数
	if workerID > generator.WORKER_ID_MAX || workerID < 0 {
		return nil, errors.New("Worker ID 必须在 0 到 31 之间")
	}
	if datacenterID > generator.DATACENTER_ID_MAX || datacenterID < 0 {
		return nil, errors.New("Datacenter ID 必须在 0 到 31 之间")
	}

	generator.workerID = workerID
	generator.datacenterID = datacenterID
	generator.sequence = 0
	generator.lastTimestamp = -1

	return generator, nil
}

// getCurrentTimestamp 获取当前时间戳（毫秒级）
func (s *SnowflakeCodeGenerator) getCurrentTimestamp() int64 {
	return time.Now().UnixNano() / 1e6
}

// waitForNextMillis 处理时钟回拨，等待下一个毫秒
func (s *SnowflakeCodeGenerator) waitForNextMillis(lastTimestamp int64) int64 {
	timestamp := s.getCurrentTimestamp()
	for timestamp <= lastTimestamp {
		timestamp = s.getCurrentTimestamp()
	}
	return timestamp
}

// GenerateCode 生成唯一 code
func (s *SnowflakeCodeGenerator) GenerateCode() (int64, error) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	timestamp := s.getCurrentTimestamp()

	if timestamp < s.lastTimestamp {
		return 0, errors.New("时钟回拨，拒绝生成 code")
	}

	if timestamp == s.lastTimestamp {
		s.sequence = (s.sequence + 1) & s.SEQUENCE_MASK
		if s.sequence == 0 {
			timestamp = s.waitForNextMillis(s.lastTimestamp)
		}
	} else {
		s.sequence = 0
	}

	s.lastTimestamp = timestamp

	// 生成随机数
	// 注意：在Go 1.20+中，rand.Seed()已被弃用，全局随机数生成器会自动初始化
	randomNum := rand.Int63n(s.RANDOM_MASK + 1)

	code := ((timestamp - s.START_TIMESTAMP) << s.TIMESTAMP_LEFT_SHIFT) |
		(s.datacenterID << s.DATACENTER_ID_SHIFT) |
		(s.workerID << s.WORKER_ID_SHIFT) |
		(randomNum << s.SEQUENCE_BITS) |
		s.sequence

	return code, nil
}

// Generate32BitStringCode 生成 32 位字符串格式的唯一 code
func (s *SnowflakeCodeGenerator) Generate32BitStringCode() string {
	code, err := s.GenerateCode()
	if err != nil {
		return ""
	}

	// 修复：使用strconv.FormatInt()正确转换为字符串
	hash := md5.Sum([]byte(strconv.FormatInt(code, 10)))
	return hex.EncodeToString(hash[:])
}

// GenerateCodeBatch 批量生成多个 code
func (s *SnowflakeCodeGenerator) GenerateCodeBatch(count int) ([]int64, error) {
	codes := make([]int64, count)
	for i := 0; i < count; i++ {
		code, err := s.GenerateCode()
		if err != nil {
			return nil, err
		}
		codes[i] = code
	}
	return codes, nil
}

// Generate32BitStringCodeBatch 批量生成多个 32 位字符串格式的 code
func (s *SnowflakeCodeGenerator) Generate32BitStringCodeBatch(count int) []string {
	codes := make([]string, count)
	for i := 0; i < count; i++ {
		code := s.Generate32BitStringCode()
		codes[i] = code
	}
	return codes
}

func main() {
	// 初始化雪花算法 code 生成器
	generator := GetInstance()
	if generator == nil {
		log.Fatalln("Failed to initialize SnowflakeCodeGenerator")
	}
	// 生成 10 个 code
	codes := generator.Generate32BitStringCodeBatch(10000)
	for _, code := range codes {
		fmt.Println(code)
	}
}
