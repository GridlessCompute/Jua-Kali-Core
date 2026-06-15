package data

import (
	"bluecollarCore/src/socket"
	"fmt"

	"github.com/GridlessCompute/epicapi"
	"github.com/prometheus/client_golang/prometheus"
)

type Gauges struct {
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

func (g *Gauges) CreateGauges(reg *prometheus.Registry) {
	metrics := []struct {
		gauge *prometheus.Gauge
		name  string
		help  string
	}{
		{&g.AverageLatency, "bluecollar_pool_average_latency", "Average latency to pool"},
		{&g.StartupTimeStamp, "bluecollar_machine_startup_timestamp", "Startup time of machine"},
		{&g.Uptime, "bluecollar_machine_uptime", "current uptime of machine"},
		{&g.LastWorkTime, "bluecollar_pool_last_work_time", "Time of last work"},
		{&g.WorkReceived, "bluecollar_pool_work_received", "Total(?) work received"},
		{&g.AverageMhs, "bluecollar_pool_average_hashrate", "Average hashrate to pool"},
		{&g.AcceptedShares, "bluecollar_pool_accepted_shares", "Shares accepted by pool"},
		{&g.RejectedShares, "bluecollar_pool_rejected_shares", "Share rejected by pool"},
		{&g.SubmittedShares, "bluecollar_pool_submitted_shares", "Shares submitted to pool"},
		{&g.LastAcceptedTime, "bluecollar_pool_last_accepted_time", "Time of last accepted work by pool"},
		{&g.NetworkDifficulty, "bluecollar_pool_network_difficulty", "Dificulty of newtwork"},
		{&g.BmsSoc, "bluecollar_bms_soc", "Battery state of charge"},
		{&g.BmsCurrent, "bluecollar_bms_current", "Battery current"},
		{&g.BmsVoltage, "bluecollar_bms_voltage", "Battery voltage"},
		{&g.CurrentSensorOne, "bluecollar_aux_current_sensor_one", "Current from hashboard"},
		{&g.CurrentSensorTwo, "bluecollar_aux_current_sensor_two", "Current from hashboard"},
		{&g.CurrentSensorThree, "bluecollar_aux_current_sensor_three", "Current from battery"},
		{&g.VoltageDivider, "bluecollar_aux_voltage_divider", "Voltage from battery"},
	}

	for _, m := range metrics {
		*m.gauge = prometheus.NewGauge(prometheus.GaugeOpts{
			Name: m.name,
			Help: m.help,
		})
		reg.MustRegister(*m.gauge)
	}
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
