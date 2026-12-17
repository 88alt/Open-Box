//go:build !linux

package openbox

// 只有 Linux 有 nftables;别的系统上这个功能不存在
func DirectAnswersEnabled() bool { return false }

func DirectAnswerEpoch() uint64 { return 0 }

func RecordDirectAnswers(answers []DirectAnswer) (int, error) { return 0, nil }

func RecordDirectAnswersAtEpoch(answers []DirectAnswer, epoch uint64) (int, error) { return 0, nil }

func RestoreDirectAnswers() (int, error) { return 0, nil }

func SaveDirectAnswers() error { return nil }

func ResetDirectAnswers() error { return nil }

func PruneDirectAnswers() (int, error) { return 0, nil }
