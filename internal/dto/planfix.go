package dto

type PlanfixLoadSettingsIn struct {
	BatchSize int
}

type PlanfixWarning struct {
	TaskID  int
	Problem string
}

type PlanfixLoadOut struct {
	Tasks     int
	Embedded  int
	Unchanged int
	Model     string
	Warnings  []PlanfixWarning
}
