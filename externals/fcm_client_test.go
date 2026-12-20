package externals

import (
	"encoding/json"
	"testing"
)

func TestNewFcmRequest(t *testing.T) {
	data := map[string]string{"type": "badge", "unread_notifications": "3"}
	silent, _ := json.Marshal(newFcmRequest("fid1", "", "", "", data))
	if got, want := string(silent), `{"fid":"fid1","data":{"type":"badge","unread_notifications":"3"}}`; got != want {
		t.Errorf("data-only push = %s, want %s", got, want)
	}
	shown, _ := json.Marshal(newFcmRequest("fid1", "Pesanan dikirim", "LP1", "", map[string]string{"unread_notifications": "1"}))
	if got, want := string(shown), `{"fid":"fid1","notification":{"title":"Pesanan dikirim","body":"LP1"},"data":{"unread_notifications":"1"}}`; got != want {
		t.Errorf("notification push = %s, want %s", got, want)
	}
}
