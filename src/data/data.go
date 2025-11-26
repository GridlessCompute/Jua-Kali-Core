package data

import (
	"bluecollarCore/src/socket"
	"fmt"

	"github.com/GridlessCompute/epicapi"
	"github.com/prometheus/client_golang/prometheus"
)

type (
	BlueCollarData struct{}
	Gauges         struct {
		// From Miner
		AverageLatency    prometheus.Gauge
		StartupTimeStamp  prometheus.Gauge
		Uptime            prometheus.Gauge
		LastWorkTime      prometheus.Gauge
		WorkReceived      prometheus.Gauge
		AverageMhs        prometheus.Gauge
		AcceptedShares    prometheus.Gauge
		RejectedShares    prometheus.Gauge
		SubmittedShares   prometheus.Gauge
		LastAcceptedTime  prometheus.Gauge
		NetworkDifficulty prometheus.Gauge
		// From Serial Middle Man
		BmsSoc     prometheus.Gauge
		BmsCurrent prometheus.Gauge
		BmsVoltage prometheus.Gauge

		CurrentSensorOne   prometheus.Gauge
		CurrentSensorTwo   prometheus.Gauge
		CurrentSensorThree prometheus.Gauge
		VoltageDivider     prometheus.Gauge
	}
)

func (g *Gauges) CreateGauges(reg *prometheus.Registry) {
	g.AverageLatency = prometheus.NewGauge(prometheus.GaugeOpts{Name: "bluecollar_pool_average_latency", Help: "Average latency to pool"})
	g.StartupTimeStamp = prometheus.NewGauge(prometheus.GaugeOpts{Name: "bluecollar_machine_startup_timestamp", Help: "Startup time of machine"})
	g.Uptime = prometheus.NewGauge(prometheus.GaugeOpts{Name: "bluecollar_machine_uptime", Help: "current uptime of machine"})
	g.LastWorkTime = prometheus.NewGauge(prometheus.GaugeOpts{Name: "bluecollar_pool_last_work_time", Help: "Time of last work"})
	g.WorkReceived = prometheus.NewGauge(prometheus.GaugeOpts{Name: "bluecollar_pool_work_received", Help: "Total(?) work received"})
	g.AverageMhs = prometheus.NewGauge(prometheus.GaugeOpts{Name: "bluecollar_pool_average_hashrate", Help: "Average hashrate to pool"})
	g.AcceptedShares = prometheus.NewGauge(prometheus.GaugeOpts{Name: "bluecollar_pool_accepted_shares", Help: "Shares accepted by pool"})
	g.RejectedShares = prometheus.NewGauge(prometheus.GaugeOpts{Name: "bluecollar_pool_rejected_shares", Help: "Share rejected by pool"})
	g.SubmittedShares = prometheus.NewGauge(prometheus.GaugeOpts{Name: "bluecollar_pool_submitted_shares", Help: "Shares submitted to pool"})
	g.LastAcceptedTime = prometheus.NewGauge(prometheus.GaugeOpts{Name: "bluecollar_pool_last_accepted_time", Help: "Time of last accepted work by pool"})
	g.NetworkDifficulty = prometheus.NewGauge(prometheus.GaugeOpts{Name: "bluecollar_pool_network_difficulty", Help: "Dificulty of newtwork"})

	g.BmsSoc = prometheus.NewGauge(prometheus.GaugeOpts{Name: "bluecollar_bms_soc", Help: "Battery state of charge"})
	g.BmsCurrent = prometheus.NewGauge(prometheus.GaugeOpts{Name: "bluecollar_bms_current", Help: "Battery current"})
	g.BmsVoltage = prometheus.NewGauge(prometheus.GaugeOpts{Name: "bluecollar_bms_voltage", Help: "Battery voltage"})

	g.CurrentSensorOne = prometheus.NewGauge(prometheus.GaugeOpts{Name: "bluecollar_aux_current_sensor_one", Help: "Current from hashboard"})
	g.CurrentSensorTwo = prometheus.NewGauge(prometheus.GaugeOpts{Name: "bluecollar_aux_current_sensor_two", Help: "Current from hashboard"})
	g.CurrentSensorThree = prometheus.NewGauge(prometheus.GaugeOpts{Name: "bluecollar_aux_current_sensor_three", Help: "Current from battery"})
	g.VoltageDivider = prometheus.NewGauge(prometheus.GaugeOpts{Name: "bluecollar_aux_voltage_divider", Help: "Voltage from battery"})

	reg.MustRegister(g.AverageLatency)
	reg.MustRegister(g.StartupTimeStamp)
	reg.MustRegister(g.Uptime)
	reg.MustRegister(g.LastWorkTime)
	reg.MustRegister(g.WorkReceived)
	reg.MustRegister(g.AverageMhs)
	reg.MustRegister(g.AcceptedShares)
	reg.MustRegister(g.RejectedShares)
	reg.MustRegister(g.SubmittedShares)
	reg.MustRegister(g.LastAcceptedTime)
	reg.MustRegister(g.NetworkDifficulty)

	reg.MustRegister(g.BmsSoc)
	reg.MustRegister(g.BmsCurrent)
	reg.MustRegister(g.BmsVoltage)

	reg.MustRegister(g.CurrentSensorOne)
	reg.MustRegister(g.CurrentSensorTwo)
	reg.MustRegister(g.CurrentSensorThree)
	reg.MustRegister(g.VoltageDivider)
}

func (g *Gauges) SetMinerMetrics(data *epicapi.SummaryResult) {
	g.AverageLatency.Set(data.Stratum.AverageLatency)
	g.StartupTimeStamp.Set(data.Session.StartupTimestamp)
	g.Uptime.Set(data.Session.Uptime)
	g.LastWorkTime.Set(data.Session.LastWorkTimestamp)
	g.WorkReceived.Set(data.Session.WorkReceived)
	g.AverageMhs.Set(data.Session.AverageMHs)
	g.AcceptedShares.Set(data.Session.Accepted)
	g.RejectedShares.Set(data.Session.Rejected)
	g.SubmittedShares.Set(data.Session.Submitted)
	g.LastAcceptedTime.Set(data.Session.LastAcceptedShareTimestamp)
	g.NetworkDifficulty.Set(data.Session.Difficulty)
}

func (g *Gauges) SetPowerMetrics(data *socket.PowerInfo) {
	data.Lock()
	defer data.Unlock()
	g.BmsSoc.Set(data.BMSSoc)
	g.BmsCurrent.Set(data.BMSAmps)
	g.BmsVoltage.Set(data.BMSVoltage)

	g.CurrentSensorOne.Set(data.CurrentOne)
	g.CurrentSensorTwo.Set(data.CurrentTwo)
	g.CurrentSensorThree.Set(data.CurrentThree)
	g.VoltageDivider.Set(data.Voltage)
}

func GetMinerSummary(miner *epicapi.EpicApi) (*epicapi.SummaryResult, error) {
	res, err := miner.Get.Summary()
	if err != nil {
		return nil, fmt.Errorf("failed to get miner data: %w", err)
	}

	return &res, nil
}
