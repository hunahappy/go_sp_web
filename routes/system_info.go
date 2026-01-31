package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/load"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/net"

	"encoding/json"
	"go_sp_web/lib"
	"net/http"
	"time"
)

// GetSystemInfo hhh
func GetSystemInfo(c echo.Context) error {
	return c.Render(http.StatusOK, "system_info.html", map[string]interface{}{
		"name": "mandu",
	})
}

// PostSystemInfo hhh
func PostSystemInfo(c echo.Context) error {
	rp := map[string]interface{}{}
	err := c.Bind(&rp)
	lib.CheckErr(err)

	percent, _ := cpu.Percent(time.Second, true)

	v, _ := mem.VirtualMemory()
	u, _ := disk.Usage("/")
	avg, _ := load.Avg()
	io, _ := net.IOCounters(false)
	temps, _ := host.SensorsTemperatures()

	json_system_info := map[string]interface{}{
		"Cpu":             percent,
		"Mem Total":       v.Total / 1024 / 1024,
		"Mem Used":        v.Used / 1024 / 1024,
		"Mem UsedPercent": v.UsedPercent,
		"Disk":            u.UsedPercent,
		"Load1":           avg.Load1,
		"Load5":           avg.Load5,
		"Load15":          avg.Load15,
		"Net Sent":        io[0].BytesSent,
		"Net Recv":        io[0].BytesRecv,
		"Temps":           temps,
	}

	str_system_info, _ := json.Marshal(json_system_info)
	return c.String(http.StatusOK, string(str_system_info))
}
