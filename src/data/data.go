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
		AverageLatency    *prometheus.GaugeVec
		StartupTimeStamp  *prometheus.GaugeVec
		Uptime            *prometheus.GaugeVec
		LastWorkTime      *prometheus.GaugeVec
		WorkReceived      *prometheus.GaugeVec
		AverageMhs        *prometheus.GaugeVec
		AcceptedShares    *prometheus.GaugeVec
		RejectedShares    *prometheus.GaugeVec
		SubmittedShares   *prometheus.GaugeVec
		LastAcceptedTime  *prometheus.GaugeVec
		NetworkDifficulty *prometheus.GaugeVec
		// From Serial Middle Man
		BmsSoc        *prometheus.GaugeVec
		BmsCurrent    *prometheus.GaugeVec
		BmsVoltage    *prometheus.GaugeVec
		CurrentSensor *prometheus.GaugeVec
	}
)

func (g *Gauges) CreateGauges(reg *prometheus.Registry) {
	g.AverageLatency = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "bluecollar_pool_average_latency", Help: "Average latency to pool"}, []string{})
	g.StartupTimeStamp = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "bluecollar_machine_startup_timestamp", Help: "Startup time of machine"}, []string{})
	g.Uptime = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "bluecollar_machine_uptime", Help: "current uptime of machine"}, []string{})
	g.LastWorkTime = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "bluecollar_pool_last_work_time", Help: "Time of last work"}, []string{})
	g.WorkReceived = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "bluecollar_pool_work_received", Help: "Total(?) work received"}, []string{})
	g.AverageMhs = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "bluecollar_pool_average_hashrate", Help: "Average hashrate to pool"}, []string{})
	g.AcceptedShares = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "bluecollar_pool_accepted_shares", Help: "Shares accepted by pool"}, []string{})
	g.RejectedShares = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "bluecollar_pool_rejected_shares", Help: "Share rejected by pool"}, []string{})
	g.SubmittedShares = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "bluecollar_pool_submitted_shares", Help: "Shares submitted to pool"}, []string{})
	g.LastAcceptedTime = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "bluecollar_pool_last_accepted_time", Help: "Time of last accepted work by pool"}, []string{})
	g.NetworkDifficulty = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "bluecollar_pool_network_difficulty", Help: "Dificulty of newtwork"}, []string{})

	g.BmsSoc = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "bluecollar_bms_soc", Help: "Battery state of charge"}, []string{})
	g.BmsCurrent = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "bluecollar_bms_current", Help: "Battery current"}, []string{})
	g.BmsVoltage = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "bluecollar_bms_voltage", Help: "Battery voltage"}, []string{})

	g.CurrentSensor = prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: "bluecollar_aux_current_sensor", Help: "Current from hashboard"}, []string{})

	reg.Register(g.AverageLatency)
	reg.Register(g.StartupTimeStamp)
	reg.Register(g.Uptime)
	reg.Register(g.LastWorkTime)
	reg.Register(g.WorkReceived)
	reg.Register(g.AverageMhs)
	reg.Register(g.AcceptedShares)
	reg.Register(g.RejectedShares)
	reg.Register(g.SubmittedShares)
	reg.Register(g.LastAcceptedTime)
	reg.Register(g.NetworkDifficulty)

	reg.Register(g.BmsSoc)
	reg.Register(g.BmsCurrent)
	reg.Register(g.BmsVoltage)

	reg.Register(g.CurrentSensor)
}

func SetMinerMetrics(g *Gauges, data *epicapi.SummaryResult) {
	g.AverageLatency.With(prometheus.Labels{}).Set(data.Stratum.AverageLatency)
	g.StartupTimeStamp.With(prometheus.Labels{}).Set(data.Session.StartupTimestamp)
	g.Uptime.With(prometheus.Labels{}).Set(data.Session.Uptime)
	g.LastWorkTime.With(prometheus.Labels{}).Set(data.Session.LastWorkTimestamp)
	g.WorkReceived.With(prometheus.Labels{}).Set(data.Session.WorkReceived)
	g.AverageMhs.With(prometheus.Labels{}).Set(data.Session.AverageMHs)
	g.AcceptedShares.With(prometheus.Labels{}).Set(data.Session.Accepted)
	g.RejectedShares.With(prometheus.Labels{}).Set(data.Session.Rejected)
	g.SubmittedShares.With(prometheus.Labels{}).Set(data.Session.Submitted)
	g.LastAcceptedTime.With(prometheus.Labels{}).Set(data.Session.LastAcceptedShareTimestamp)
	g.NetworkDifficulty.With(prometheus.Labels{}).Set(data.Session.Difficulty)
}

func SetBmsMetrics(g *Gauges, data *socket.PowerInfo) {
	g.BmsSoc.With(prometheus.Labels{}).Set(data.Soc)
	g.BmsCurrent.With(prometheus.Labels{}).Set(data.Current)
	g.BmsVoltage.With(prometheus.Labels{}).Set(data.Voltage)
	g.CurrentSensor.With(prometheus.Labels{ /* SHould Probably Add Device Register Here*/ }).Set(data.Amps)
}

func GetMinerSummary(miner *epicapi.EpicApi) (*epicapi.SummaryResult, error) {
	res, err := miner.Get.Summary()
	if err != nil {
		return nil, fmt.Errorf("failed to get miner data: %w", err)
	}

	return &res, nil
}

func ProcessMinerSummary(data *epicapi.SummaryResult) *BlueCollarData {
	return nil
}
