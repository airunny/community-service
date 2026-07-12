package code

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"net"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	processID       = processUniqueFromIP()
	couponIDCounter = readRandomUint32()
	maxHost         = 1000
)

type Business string

const (
	BusinessCoupon     Business = "C" // 优惠券
	BusinessRightsPack Business = "R" // 权益包
	BusinessUserCoupon Business = "U" // 用户优惠券
)

// Generate generates a new ID.
// The ID consists of:
// 8-digit time + 1-digit business code + 1-digit channel code (if applicable) +
// process_id (randomly generated between 0-999 based on IP) + a counter (maximum of 4,294,967,295 data entries).
// The 8-digit time can be defined by parameters according to business requirements as day, hour, minute, or second.
// The default 8-digit time format is 20060102, which means up to 4,294,967,295 billion IDs can be generated within a single day.
// If this limit is exceeded, duplication may occur.
func Generate(business Business, opts ...Option) string {
	o := defaultOptions()

	for _, opt := range opts {
		opt(o)
	}

	var (
		now        = time.Now()
		counterStr = strconv.Itoa(int(now.UnixMilli()))
	)

	switch business {
	case BusinessCoupon:
		counterStr = strconv.Itoa(int(atomic.AddUint32(&couponIDCounter, 1)))
	}
	return now.Format(string(o.layout)) + string(business) + o.channel + processID + counterStr
}

//func processUnique() string {
//	var buf [4]byte
//	_, err := rand.Read(buf[:])
//	if err != nil {
//		panic(err)
//	}
//	num := binary.BigEndian.Uint32(buf[:])
//	return fmt.Sprintf("%d", num)
//}

func readRandomUint32() uint32 {
	var b [4]byte
	_, err := io.ReadFull(rand.Reader, b[:])
	if err != nil {
		panic(fmt.Errorf("cannot initialize objectid package with crypto.rand.Reader: %w", err))
	}
	return (uint32(b[0]) << 0) | (uint32(b[1]) << 8) | (uint32(b[2]) << 16) | (uint32(b[3]) << 24)
}

func processUniqueFromIP() string {
	interfaces, err := net.Interfaces()
	if err != nil {
		panic(err)
	}

	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}

			ip := ipNet.IP.To4()
			if ip != nil && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() {
				return processIDFromIP(ip)
			}
		}
	}
	panic("no suitable IPv4 address found")
}

func processIDFromIP(ip net.IP) string {
	id := ipToUint32(ip) % uint32(maxHost)
	return fmt.Sprintf("%03d", id)
}

func ipToUint32(ip net.IP) uint32 {
	ip = ip.To4()
	if ip == nil {
		return 0
	}
	return uint32(ip[0])<<24 | uint32(ip[1])<<16 | uint32(ip[2])<<8 | uint32(ip[3])
}

//func uint32ToIP(ipNum uint32) string {
//	return fmt.Sprintf("%d.%d.%d.%d",
//		byte(ipNum>>24),
//		byte(ipNum>>16),
//		byte(ipNum>>8),
//		byte(ipNum))
//}

func ProcessIDFromRedis(serviceName string, redisClient redis.Cmdable) error {
	var (
		key = fmt.Sprintf("processID:%s", serviceName)
		ctx = context.Background()
	)

	id, err := redisClient.Incr(ctx, key).Result()
	if err != nil {
		return err
	}
	_ = redisClient.Expire(ctx, key, time.Hour*24)
	processID = strconv.Itoa(int(id))
	return nil
}
