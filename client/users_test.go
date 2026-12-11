package client

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// The API reads the name from a nested "user" object; sent flat it is ignored.
func TestUpdateUserNestsName(t *testing.T) {
	var got string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch || r.URL.Path != "/api/account/users/someuser/" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		body, _ := io.ReadAll(r.Body)
		got = string(body)
		w.Write([]byte(`{"role":2,"user":{"username":"someuser","first_name":"Ada","last_name":"Lovelace","email":"old@example.com"}}`))
	}))
	defer server.Close()
	c, _ := NewClient(&Config{BaseURL: server.URL, Token: "t"})

	user, err := c.Users.UpdateUser("someuser", &UserObj{FirstName: "Ada", LastName: "Lovelace", Email: "new@example.com", Role: 2})
	if err != nil {
		t.Fatal(err)
	}
	if want := `{"role":2,"user":{"first_name":"Ada","last_name":"Lovelace"}}`; got != want {
		t.Errorf("body = %s, want %s", got, want)
	}
	if user.User.FirstName != "Ada" || user.Role != 2 {
		t.Errorf("user = %+v", user)
	}
}
