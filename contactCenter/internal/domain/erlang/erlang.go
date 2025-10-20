package erlang

import (
	"company/ipcc/aecbase/errors"
	"context"
	"fmt"
	"math"
)

// Erlang : Erlang struct
type Erlang struct {
	NumberOFCalls          int
	PeriodOfTimeMin        int
	AverageHandlingTimeSec float64
	ServiceLevelPercent    float64
	TargetAnswerTimeSec    float64
	Shrinkage              float64
	MaxOccupancy           float64
	Intensity              float64
	NumberOfAgent          int
	TopRow                 float64
	BottomRow              float64
	Util                   float64
	ErlangC                float64
}

// ServiceLevel :
func (e *Erlang) ServiceLevel(ctx context.Context) any {
	serviceLevels := e.serviceLevel()

	probWait := e.probCallWaits()
	callWaitsPercent := probWait[1]
	serviceLevelPercent := serviceLevels[1]
	minOperator := int(e.Intensity)
	if e.Intensity < 1 {
		minOperator = 1
	}

	// Average Speed of Answer (ASA)
	maxOccupancy := fmt.Sprintf("%.2f", (float64(e.Intensity)/float64(e.NumberOfAgent))*100)

	// Average Speed of Answer (ASA)
	avgSpeedAns := fmt.Sprintf("%.2f", probWait[0]*float64(e.AverageHandlingTimeSec)/(float64(e.NumberOfAgent)-float64(e.Intensity)))

	// Calls per Second
	callPerSec := fmt.Sprintf("%.2f", float64(e.NumberOFCalls)/float64(e.PeriodOfTimeMin*60))

	result := map[string]interface{}{
		"call_per_second":           callPerSec,
		"minimum_required_operator": fmt.Sprint(minOperator),
		"maximum_occupancy":         maxOccupancy,
		"probability_call_waits":    fmt.Sprint(callWaitsPercent),
		"average_speed_answer":      avgSpeedAns,
		"service_level_percent":     fmt.Sprint(serviceLevelPercent),
	}

	return result

}

// serviceLevel calculate service level of call center
func (e *Erlang) serviceLevel() []float64 {

	e.Intensity = float64(e.NumberOFCalls/(e.PeriodOfTimeMin*60.0)) * e.AverageHandlingTimeSec
	serviceLvl := 1 - (e.probCallWaits()[0] * math.Exp(-((float64(e.NumberOfAgent)-e.Intensity)*e.TargetAnswerTimeSec)/e.AverageHandlingTimeSec))
	if serviceLvl > 1 {
		serviceLvl = 1
	}
	if serviceLvl < 0 {
		serviceLvl = 0
		// flag := false
		return []float64{serviceLvl, 0}
	}

	serviceLvlPercent := math.Round(serviceLvl*100*100) / 100
	// flag := true
	return []float64{serviceLvl, serviceLvlPercent}
}

func (e *Erlang) probCallWaits() []float64 {
	e.Intensity = float64(e.NumberOFCalls) / float64(e.PeriodOfTimeMin*60.0) * e.AverageHandlingTimeSec
	occupancy := e.Intensity / float64(e.NumberOfAgent)
	An := 1.0
	SumAk := 0.0

	for k := e.NumberOfAgent; k >= 0; k-- {
		Ak := An * float64(k) / float64(e.Intensity)
		SumAk += Ak
		An = Ak
	}

	probCallW := 1.0 / (1.0 + (float64(1-occupancy) * SumAk))

	if probCallW < 0 {
		probCallW = 0
	}
	if probCallW > 1 {
		probCallW = 1
	}
	probCallWPercent := math.Round(probCallW*100*100) / 100
	return []float64{probCallW, probCallWPercent}
}

// AgentsReq :
func (e *Erlang) agentsReq() (int, error) {

	e.Intensity = float64(e.NumberOFCalls) / float64(e.PeriodOfTimeMin*60.0) * e.AverageHandlingTimeSec
	minAgents := int(e.Intensity)
	if minAgents == 0 {
		minAgents = 1
	}
	e.NumberOfAgent = minAgents
	for e.serviceLevel()[0] < e.ServiceLevelPercent {
		e.NumberOfAgent++
	}
	mo := e.Intensity / float64(e.NumberOfAgent)
	if mo > e.MaxOccupancy {
		for e.Intensity/float64(e.NumberOfAgent) > e.MaxOccupancy {
			e.NumberOfAgent++
		}
	}
	if e.NumberOfAgent > 600 {
		return 0, errors.New("this calculator only works up to 600 Agents")
	}

	return int(e.NumberOfAgent), nil
}

func (e *Erlang) agentsFTE() (int, error) {

	e.Intensity = float64(e.NumberOFCalls) / float64(e.PeriodOfTimeMin*60.0) * e.AverageHandlingTimeSec
	minAgents := int(e.Intensity)
	if minAgents < 1 {
		minAgents = 1
	}
	e.NumberOfAgent = (minAgents)
	for e.serviceLevel()[0] < e.ServiceLevelPercent {
		e.NumberOfAgent++
	}
	mo := e.Intensity / float64(e.NumberOfAgent)
	if mo > e.MaxOccupancy {
		for e.Intensity/float64(e.NumberOfAgent) > e.MaxOccupancy {
			e.NumberOfAgent++
		}
	}
	if e.Shrinkage < 0 {
		e.Shrinkage = 0
	}
	if e.Shrinkage > 1 {
		e.Shrinkage = 0.99
	}
	agentsFTE := int(math.Round(float64(e.NumberOfAgent) / (1 - e.Shrinkage)))
	if agentsFTE > 600 {
		return 0, errors.New("this calculator only works up to 600 Agents")
	}

	return agentsFTE, nil
}

// CalculateNumberOfAgent :
func (e *Erlang) CalculateNumberOfAgent(ctx context.Context) (map[string]interface{}, error) {

	var numAgent int
	var err error
	if e.Shrinkage == 0 {
		numAgent, err = e.agentsReq()
		if err != nil {
			return nil, err
		}
	} else {
		numAgent, err = e.agentsFTE()
		if err != nil {
			return nil, err
		}
	}

	pc := e.probCallWaits()
	sl := e.serviceLevel()
	PCallWaitsP := fmt.Sprintf("%.2f", pc[1])
	serviceLevelP := fmt.Sprintf("%.2f", sl[1])

	minOperator := int(e.Intensity)
	if int(e.Intensity) == 0 {
		minOperator = 1
	}
	maxOccupancy := fmt.Sprintf("%.2f", (e.Intensity/float64(e.NumberOfAgent))*100)
	avgSpeedAns := fmt.Sprintf("%.2f", pc[0]*e.AverageHandlingTimeSec/(float64(e.NumberOfAgent)-e.Intensity))
	callPerSec := fmt.Sprintf("%.2f", float64(e.NumberOFCalls)/(float64(e.PeriodOfTimeMin)*60.0))

	result := map[string]interface{}{
		"call_per_second":           callPerSec,
		"minimum_required_operator": minOperator,
		"maximum_occupancy":         maxOccupancy,
		"probability_call_waits":    PCallWaitsP,
		"average_speed_answer":      avgSpeedAns,
		"number_of_operator":        numAgent,
		"service_level_percent":     serviceLevelP,
	}

	return result, nil
}
