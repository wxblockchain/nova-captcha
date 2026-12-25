package captcha

type NoOpStore struct {
}

// Set sets the digits for the captcha id.
func (n *NoOpStore) Set(id string, value string) error {
	return nil
}

// Get returns stored digits for the captcha id. Clear indicates
// whether the captcha must be deleted from the store.
func (n *NoOpStore) Get(id string, clear bool) string {
	return ""
}

//Verify captcha's answer directly
func (n *NoOpStore) Verify(id, answer string, clear bool) bool {
	return true
}
