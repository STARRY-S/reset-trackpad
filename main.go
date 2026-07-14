package main

import (
	"encoding/json"
	"os"

	"github.com/google/gousb"
	"github.com/sirupsen/logrus"
)

const (
	AppleVendorID   gousb.ID = 0x05ac // Apple 官方 Vendor ID (Decimal: 1452)
	MagicTrackpadID gousb.ID = 0x0324 // 妙控板有线模式 Product ID (Decimal: 804)
)

func main() {
	if os.Getenv("DEBUG") != "" {
		logrus.SetLevel(logrus.DebugLevel)
		logrus.Debug("Debug output enabled")
	}

	// 1. 初始化 libusb 上下文
	ctx := gousb.NewContext()
	defer ctx.Close()

	logrus.Println("正在扫描 Apple USB 设备...")

	// 2. 寻找所有 Apple 生产的设备
	devs, err := ctx.OpenDevices(func(desc *gousb.DeviceDesc) bool {
		return desc.Vendor == AppleVendorID && desc.Product == MagicTrackpadID
	})
	if err != nil {
		logrus.Fatalf("打开 USB 设备失败: %v", err)
	}
	defer func() {
		for _, d := range devs {
			b, _ := json.MarshalIndent(d, "", "  ")
			logrus.Debugf("DEV: %v", string(b))
			d.Close()
		}
	}()

	if len(devs) == 0 {
		logrus.Fatal("未找到任何连接的 Apple USB 设备，请确认线缆是否插紧。")
	}

	// 3. 对匹配到的设备发起 Reset 指令
	for _, d := range devs {
		logrus.Infof("发现设备: %s，正在尝试发起硬件级重置...", d.String())

		// 核心：调用 USB 端口重置
		if err := d.Reset(); err != nil {
			logrus.Infof("⚠️ 重置失败 (可能需要 sudo 权限): %v", err)
		} else {
			logrus.Infof("✅ 设备重置成功！它应该已经重新连接了。")
		}
	}
}
