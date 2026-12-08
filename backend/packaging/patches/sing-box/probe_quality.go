package urltest

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/sagernet/sing-box/option"
)

const qualitySamples = 10

type ProbeQuality struct {
	Delay           float64
	Jitter          float64
	HasJitter       bool
	Availability    float64
	HasAvailability bool
	BaselineApplied bool
}

type qualitySample struct {
	at    int64
	value uint16
}

type recentProbeQuality struct {
	delays      [qualitySamples]qualitySample
	jitters     [qualitySamples]qualitySample
	outcomes    [qualitySamples]qualitySample // value 1 = ok, 0 = failure
	lastSuccess qualitySample
}

func addQualitySample(samples *[qualitySamples]qualitySample, at time.Time, value uint16) {
	copy(samples[:], samples[1:])
	samples[qualitySamples-1] = qualitySample{at.UnixMilli(), value}
}

func (q *recentProbeQuality) record(previous, current ProbeResult) {
	if current.Time.IsZero() || errors.Is(current.Err, context.Canceled) {
		return
	}
	if current.Err != nil || current.Delay == 0 {
		addQualitySample(&q.outcomes, current.Time, 0)
		return
	}
	addQualitySample(&q.outcomes, current.Time, 1)
	addQualitySample(&q.delays, current.Time, current.Delay)
	gap := current.Time.Sub(previous.Time)
	if previous.Err == nil && previous.Delay > 0 && gap >= 0 && gap < 10*time.Minute {
		addQualitySample(&q.jitters, current.Time, max(current.Delay, previous.Delay)-min(current.Delay, previous.Delay))
	} else if q.lastSuccess.value > 0 && q.lastSuccess.at > 0 {
		lastGap := current.Time.UnixMilli() - q.lastSuccess.at
		if lastGap >= 0 && lastGap < int64(10*time.Minute/time.Millisecond) {
			start := current.Time.Add(-24 * time.Hour).UnixMilli()
			failures := 0
			for _, sample := range q.outcomes {
				if sample.at > start && sample.at <= current.Time.UnixMilli() && sample.value == 0 {
					failures++
				}
			}
			// Only compute cross-failure jitter for repeatedly flapping nodes so
			// a single transient failure does not distort an otherwise steady series.
			if failures >= 2 {
				addQualitySample(&q.jitters, current.Time, max(current.Delay, q.lastSuccess.value)-min(current.Delay, q.lastSuccess.value))
			}
		}
	}
	q.lastSuccess = qualitySample{at: current.Time.UnixMilli(), value: current.Delay}
}

func (q *recentProbeQuality) summarize(now time.Time) ProbeQuality {
	start, end := now.Add(-24*time.Hour).UnixMilli(), now.UnixMilli()
	var delays [qualitySamples]float64
	count := 0
	for _, sample := range q.delays {
		if sample.value > 0 && sample.at > start && sample.at <= end {
			delays[count] = float64(sample.value)
			count++
		}
	}
	result := ProbeQuality{Delay: bandwidthMedian(delays[:count])}
	sum, count := 0, 0
	for _, sample := range q.jitters {
		if sample.at != 0 && sample.at > start && sample.at <= end {
			sum += int(sample.value)
			count++
		}
	}
	if count > 0 {
		result.Jitter = float64(sum) / float64(count)
		result.HasJitter = true
	}
	total, failures := 0, 0
	for _, sample := range q.outcomes {
		if sample.at != 0 && sample.at > start && sample.at <= end {
			total++
			if sample.value == 0 {
				failures++
			}
		}
	}
	if total >= 3 && failures >= 2 {
		availability := 100 * float64(total-failures) / float64(total)
		if availability < 85 {
			result.Availability = availability
			result.HasAvailability = true
		}
	}
	return result
}

func (s *HistoryStorage) LoadProbeQuality(tag, link string, now time.Time) ProbeQuality {
	s.probeAccess.Lock()
	entry := s.probes[probeKey{tag, probeLinkDefault(link)}]
	if entry == nil || entry.quality == nil {
		s.probeAccess.Unlock()
		return ProbeQuality{}
	}
	q := *entry.quality
	s.probeAccess.Unlock()
	return q.summarize(now)
}

// Keep these curves and formulas in sync with panel/server/system/node-quality-model.mjs
// and panel/server-go/internal/probe/quality_model.go.
const unmeasuredDownloadEstimateFactor = 0.85

var latencyScoreCurve = [][2]float64{{0, 100}, {80, 100}, {150, 92}, {250, 82}, {400, 65}, {650, 35}, {1000, 0}}
var jitterScoreCurve = [][2]float64{{0, 100}, {15, 100}, {30, 90}, {60, 75}, {100, 50}, {220, 0}}
var bandwidthScoreCurve = [][2]float64{{0, 0}, {2, 0}, {10, 45}, {25, 70}, {50, 85}, {100, 93}, {250, 100}}

func jsRound(v float64) float64 {
	return math.Floor(v + 0.5)
}

func metricQuality(value float64, curve [][2]float64) float64 {
	if value <= curve[0][0] {
		return curve[0][1]
	}
	for i := 1; i < len(curve); i++ {
		if value <= curve[i][0] {
			x0, y0 := curve[i-1][0], curve[i-1][1]
			x1, y1 := curve[i][0], curve[i][1]
			return jsRound(y0 + (y1-y0)*(value-x0)/(x1-x0))
		}
	}
	return curve[len(curve)-1][1]
}

func downloadFailurePenalty100(failWeight float64) float64 {
	if failWeight <= 0 || math.IsNaN(failWeight) {
		return 0
	}
	if math.IsInf(failWeight, 1) {
		return 100.0
	}
	p := 20.0 * (math.Pow(1.5, failWeight) - 1.0)
	if p >= 100.0 {
		return 100.0
	}
	if p < 0 {
		return 0
	}
	return p
}

func downloadQualityScore(mbps float64, failWeight float64) float64 {
	if mbps <= 0 || math.IsNaN(mbps) || math.IsInf(mbps, 0) {
		return 0
	}
	dl := metricQuality(mbps, bandwidthScoreCurve)
	if failWeight > 0 && !math.IsNaN(failWeight) {
		dl -= downloadFailurePenalty100(failWeight)
		if dl < 0 {
			return 0
		}
	}
	return dl
}

func IsDownloadPenalizedToFailed(mbps float64, failWeight float64) bool {
	if mbps <= 0 || math.IsNaN(mbps) || math.IsInf(mbps, 0) {
		return true
	}
	if failWeight <= 0 || math.IsNaN(failWeight) {
		return false
	}
	penalty := downloadFailurePenalty100(failWeight)
	if penalty >= 100.0 {
		return true
	}
	return metricQuality(mbps, bandwidthScoreCurve)-penalty <= 0
}

func qualityScore(probe ProbeQuality, mbps float64, weights option.NodeScoreWeights) (float64, bool) {
	return qualityScoreWithState(probe, mbps, 0, false, weights)
}

func qualityScoreWithFailures(probe ProbeQuality, mbps float64, failWeight float64, weights option.NodeScoreWeights) (float64, bool) {
	return qualityScoreWithState(probe, mbps, failWeight, false, weights)
}

func qualityScoreWithState(probe ProbeQuality, mbps float64, failWeight float64, downloadFailed bool, weights option.NodeScoreWeights) (float64, bool) {
	totalWeight := 0.0
	score := 0.0
	nonDownloadWeight := 0.0
	nonDownloadScore := 0.0
	if weights.Latency > 0 && !math.IsInf(weights.Latency, 0) {
		totalWeight += weights.Latency
		if probe.Delay > 0 && !math.IsNaN(probe.Delay) && !math.IsInf(probe.Delay, 0) {
			part := metricQuality(probe.Delay, latencyScoreCurve) * weights.Latency
			score += part
			nonDownloadScore += part
			nonDownloadWeight += weights.Latency
		}
	}
	if weights.Jitter > 0 && !math.IsInf(weights.Jitter, 0) {
		totalWeight += weights.Jitter
		if probe.HasJitter && !math.IsNaN(probe.Jitter) && !math.IsInf(probe.Jitter, 0) {
			part := metricQuality(probe.Jitter, jitterScoreCurve) * weights.Jitter
			score += part
			nonDownloadScore += part
			nonDownloadWeight += weights.Jitter
		}
	}
	if weights.Download > 0 && !math.IsInf(weights.Download, 0) {
		totalWeight += weights.Download
		if !downloadFailed && mbps > 0 && !math.IsNaN(mbps) && !math.IsInf(mbps, 0) {
			if dl := downloadQualityScore(mbps, failWeight); dl > 0 {
				score += dl * weights.Download
			}
		} else if !downloadFailed && nonDownloadWeight > 0 {
			score += ((nonDownloadScore / nonDownloadWeight) * unmeasuredDownloadEstimateFactor) * weights.Download
		}
	}
	if totalWeight <= 0 {
		return 0, false
	}
	total := jsRound(score / totalWeight)
	if (probe.HasAvailability || probe.Availability > 0) && probe.Availability < 85 {
		total = jsRound(total * probe.Availability / 85)
		if total < 0 {
			total = 0
		}
	}
	return total, true
}
