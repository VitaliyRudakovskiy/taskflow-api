package task

import "strings"

func (in *CreateTaskInput) Validate() error {
	if in.Status == "" {
		in.Status = StatusTodo
	}
	title, status, err := validateCommon(in.Title, in.Status)
	if err != nil {
		return err
	}
	in.Title = title
	in.Status = status
	return nil
}

func (in *UpdateTaskInput) Validate() error {
	title, status, err := validateCommon(in.Title, in.Status)
	if err != nil {
		return err
	}
	in.Title = title
	in.Status = status
	return nil
}

func validateCommon(title, status string) (string, string, error) {
	trimmed := strings.TrimSpace(title)
	if trimmed == "" {
		return "", "", ErrTitleRequired
	}
	if !isValidStatus(status) {
		return "", "", ErrStatusInvalid
	}
	return trimmed, status, nil
}

func isValidStatus(status string) bool {
	switch status {
	case StatusTodo, StatusInProgress, StatusDone:
		return true
	default:
		return false
	}
}
