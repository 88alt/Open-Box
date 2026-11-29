package bandwidth

// 不同测速站点的带宽样本彼此隔离:切换站点后重新累计,切回原站点继续用此前的样本。

// maxSamplesPerBasis 是每个节点在每个测速基准下最多保留的样本数。
const maxSamplesPerBasis = 48

func (s Sample) basis() string {
	if s.Basis == "" {
		return EndpointCloudflare
	}
	return s.Basis
}

// forBasis 给出这个节点在某个基准下的测量视图:历史只留该基准的样本,
// 当前值取其中最后一条;这个基准下还没测过就回空结果。
func (m Measurement) forBasis(basis string) Measurement {
	var history []Sample
	for _, sample := range m.History {
		if sample.basis() == basis {
			history = append(history, sample)
		}
	}
	if len(history) == 0 {
		// 历史被清空(超出保留时长)但最近一次就是本基准测的:时间和状态照留
		if len(m.History) == 0 && m.Sample.basis() == basis {
			return m
		}
		return Measurement{}
	}
	last := history[len(history)-1]
	out := m
	out.History = history
	// 最近一次测的是别的站点:错误信息和时间要换成本基准那条的
	if m.Sample.basis() != basis {
		out = Measurement{Sample: last, CompletedAt: last.At, History: history}
	}
	return out
}

// capPerBasis 按基准分别裁到上限,保持时间顺序。
func capPerBasis(history []Sample) []Sample {
	count := map[string]int{}
	keep := make([]bool, len(history))
	for i := len(history) - 1; i >= 0; i-- {
		b := history[i].basis()
		count[b]++
		keep[i] = count[b] <= maxSamplesPerBasis
	}
	out := make([]Sample, 0, len(history))
	for i, sample := range history {
		if keep[i] {
			out = append(out, sample)
		}
	}
	return out
}
