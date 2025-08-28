// internal/pending/pending.go
package pending

import "sync"

type User struct {
    FirstName string
    LastName  string
    Username  string
    Email     string
    Password  string
    OTP       string
}

var (
    mu sync.Mutex
    m  = make(map[string]*User) // keyed by email
)

func Put(u *User) {
    mu.Lock()
    defer mu.Unlock()
    m[u.Email] = u
}

func Get(email string) (*User, bool) {
    mu.Lock()
    defer mu.Unlock()
    u, ok := m[email]
    return u, ok
}
func Delete(email string) {
    mu.Lock()
    defer mu.Unlock()
    delete(m, email)
}

