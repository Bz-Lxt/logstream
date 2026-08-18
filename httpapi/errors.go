package httpapi

func errText(err error) string {
	if err == nil {
		return "ok"
	}
	return err.Error()
}
