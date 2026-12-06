//go:build integration

package controllers_test

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strings"
	"testing"
	"time"

	"github.com/l2-academy/backend/internal/models"
	"github.com/l2-academy/backend/internal/seed"
	"github.com/l2-academy/backend/internal/testutil"
)

func pngBytes(t *testing.T) []byte {
	t.Helper()

	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}

	return b.Bytes()
}

func jpegBytes(t *testing.T) []byte {
	t.Helper()

	var b bytes.Buffer
	if err := jpeg.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2)), nil); err != nil {
		t.Fatal(err)
	}

	return b.Bytes()
}

// multipartBody builds an upload whose declared name and content type are chosen by the (untrusted) client.
func multipartBody(t *testing.T, field, filename, contentType string, content []byte) (string, testutil.Opt) {
	t.Helper()

	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	if field != "" {
		h := textproto.MIMEHeader{}
		h.Set("Content-Disposition", `form-data; name="`+field+`"; filename="`+filename+`"`)
		h.Set("Content-Type", contentType)
		part, err := w.CreatePart(h)
		if err != nil {
			t.Fatal(err)
		}
		part.Write(content)
	}
	w.Close()

	return b.String(), testutil.WithHeader("Content-Type", w.FormDataContentType())
}

func upload(app *testutil.App, as testutil.Opt, field, filename, contentType string, content []byte) *testutil.Resp {
	app.T.Helper()
	body, ct := multipartBody(app.T, field, filename, contentType, content)

	return app.Do(http.MethodPost, "/api/profile/avatar", body, as, ct)
}

func userByEmail(t *testing.T, app *testutil.App, email string) models.User {
	t.Helper()

	var u models.User
	if err := app.DB.Where("email = ?", email).Take(&u).Error; err != nil {
		t.Fatalf("load %s: %v", email, err)
	}

	return u
}

func TestShowProfile(t *testing.T) {
	app := testutil.NewApp(t)
	app.Revoke(student2)

	d := app.Do(http.MethodGet, "/api/profile", nil, asUser(app, student)).Data()
	acc := d["access"].(map[string]any)
	if d["level"] != "B1" || acc["plan"] != "Pro D" {
		t.Errorf("profile = %v", d)
	}

	as := asUser(app, student2)
	if d := app.Do(http.MethodGet, "/api/profile", nil, as).Data(); d["access"] != nil {
		t.Errorf("a student without a plan has access = %v", d["access"])
	}

	// An expired plan is not reported.
	u := userByEmail(t, app, student2)
	plan := "Old plan"
	if err := app.DB.Create(&models.AccessGrant{UserID: u.ID, Kind: "subscription", Plan: &plan, EndsAt: time.Now().Add(-time.Hour)}).Error; err != nil {
		t.Fatal(err)
	}
	if d := app.Do(http.MethodGet, "/api/profile", nil, as).Data(); d["access"] != nil {
		t.Errorf("an expired plan is reported: %v", d["access"])
	}

	if r := app.Do(http.MethodGet, "/api/profile", nil); r.Code != 401 {
		t.Errorf("anonymous = %d", r.Code)
	}
}

func TestUpdateProfile(t *testing.T) {
	app := testutil.NewApp(t)
	as := asUser(app, student)

	r := app.Do(http.MethodPatch, "/api/profile", map[string]any{
		"name": " Siswa Satu Baru ", "username": "siswa-one", "email": student, "phone_number": "0812345", "bio": "Hello",
	}, as)
	if r.Code != 200 || r.Data()["message"] != "Profile updated." {
		t.Fatalf("update = %d %s", r.Code, r.Body)
	}

	u := userByEmail(t, app, student)
	if u.Name != "Siswa Satu Baru" || *u.Username != "siswa-one" || *u.PhoneNumber != "0812345" || *u.Bio != "Hello" {
		t.Errorf("stored user = %+v", u)
	}
	if u.EmailVerifiedAt == nil {
		t.Error("keeping the same email must keep it verified")
	}

	// "" clears an optional field to NULL, and saving your own username again is not a conflict.
	app.Do(http.MethodPatch, "/api/profile", map[string]any{"name": "S", "username": "", "email": student, "phone_number": "0812345", "bio": ""}, as)
	if u := userByEmail(t, app, student); u.Username != nil || u.Bio != nil || u.PhoneNumber == nil {
		t.Errorf("after clearing: username=%v bio=%v phone=%v", u.Username, u.Bio, u.PhoneNumber)
	}
}

func TestUpdateProfileEmailChangeNeedsReverification(t *testing.T) {
	app := testutil.NewApp(t)
	as := asUser(app, student)

	body := map[string]any{"name": "S", "email": "New.Address@L2-Academy.test"}
	if r := app.Do(http.MethodPatch, "/api/profile", body, as); r.Code != 422 {
		t.Fatalf("email change without the password = %d %s", r.Code, r.Body)
	}

	body["current_password"] = "password123"
	r := app.Do(http.MethodPatch, "/api/profile", body, as)
	if r.Code != 200 {
		t.Fatalf("update = %d %s", r.Code, r.Body)
	}

	var u models.User
	if err := app.DB.Where("email = ?", "new.address@l2-academy.test").Take(&u).Error; err != nil {
		t.Fatalf("email was not stored lowercase: %v", err)
	}
	if u.EmailVerifiedAt != nil {
		t.Error("a changed email must become unverified")
	}
	if mails := app.Outbox.To("new.address@l2-academy.test"); len(mails) != 1 || !strings.Contains(mails[0].Body, "/api/auth/email/verify?") {
		t.Errorf("verification mail = %+v", mails)
	}
}

func TestUpdateProfileValidationAndConflicts(t *testing.T) {
	app := testutil.NewApp(t)
	as := asUser(app, student)

	other := userByEmail(t, app, student2)
	username, phone := "taken-name", "0899"
	app.DB.Model(&other).Updates(map[string]any{"username": username, "phone_number": phone})

	tests := []struct {
		name string
		body map[string]any
		want map[string]string
	}{
		{"missing fields", map[string]any{}, map[string]string{"name": "The name field is required.", "email": "The email field is required."}},
		{"email taken", map[string]any{"name": "S", "email": student2, "current_password": "password123"}, map[string]string{"email": "The email has already been taken."}},
		{"username and phone taken", map[string]any{"name": "S", "email": student, "username": username, "phone_number": phone},
			map[string]string{"username": "The username has already been taken.", "phone_number": "The phone number has already been taken."}},
		{"phone too long", map[string]any{"name": "S", "email": student, "phone_number": strings.Repeat("1", 21)},
			map[string]string{"phone_number": "The phone number may not be greater than 20 characters."}},
		{"blank name", map[string]any{"name": "  ", "email": student}, map[string]string{"name": "The name field is required."}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := app.Do(http.MethodPatch, "/api/profile", tt.body, as)

			if r.Code != 422 {
				t.Fatalf("status = %d: %s", r.Code, r.Body)
			}
			for field, msg := range tt.want {
				if r.Data()[field] != msg {
					t.Errorf("%s = %v, want %q", field, r.Data()[field], msg)
				}
			}
		})
	}
}

func TestAvatarLifecycle(t *testing.T) {
	app := testutil.NewApp(t)
	as := asUser(app, student)
	img := pngBytes(t)

	r := upload(app, as, "avatar", "me.png", "image/png", img)
	if r.Code != 200 || r.Data()["message"] != "Photo updated." {
		t.Fatalf("upload = %d %s", r.Code, r.Body)
	}
	url := r.Data()["avatar"].(string)
	if !strings.HasPrefix(url, "/api/files/avatars/") || !strings.HasSuffix(url, ".png") {
		t.Fatalf("avatar url = %q", url)
	}
	if u := userByEmail(t, app, student); u.Avatar == nil || *u.Avatar != url {
		t.Errorf("users.avatar = %v, want %s", u.Avatar, url)
	}

	served := app.Do(http.MethodGet, url, nil)
	if served.Code != 200 || served.Header().Get("Content-Type") != "image/png" || served.Header().Get("X-Content-Type-Options") != "nosniff" ||
		!bytes.Equal(served.Body.Bytes(), img) {
		t.Errorf("served = %d %s nosniff=%q", served.Code, served.Header().Get("Content-Type"), served.Header().Get("X-Content-Type-Options"))
	}

	// Replacing the photo deletes the old file, but only after the new one is in place.
	second := upload(app, as, "avatar", "me.jpg", "image/jpeg", jpegBytes(t)).Data()["avatar"].(string)
	if second == url || !strings.HasSuffix(second, ".jpg") {
		t.Errorf("second avatar = %q", second)
	}
	if r := app.Do(http.MethodGet, url, nil); r.Code != 404 {
		t.Errorf("the replaced file is still served: %d", r.Code)
	}
	if r := app.Do(http.MethodGet, second, nil); r.Code != 200 || r.Header().Get("Content-Type") != "image/jpeg" {
		t.Errorf("the new file = %d %s", r.Code, r.Header().Get("Content-Type"))
	}

	if r := app.Do(http.MethodDelete, "/api/profile/avatar", nil, as); r.Code != 200 || r.Data()["message"] != "Photo removed." {
		t.Errorf("delete = %d %s", r.Code, r.Body)
	}
	if u := userByEmail(t, app, student); u.Avatar != nil {
		t.Errorf("users.avatar after delete = %v", *u.Avatar)
	}
	if r := app.Do(http.MethodGet, second, nil); r.Code != 404 {
		t.Errorf("the deleted file is still served: %d", r.Code)
	}
}

func TestAvatarRejectsBadUploads(t *testing.T) {
	app := testutil.NewApp(t)
	as := asUser(app, student)

	const badType = "The avatar must be a PNG, JPEG or WebP image."
	tests := []struct {
		name string
		do   func() *testutil.Resp
		want string
	}{
		{"text pretending to be a png", func() *testutil.Resp {
			return upload(app, as, "avatar", "evil.png", "image/png", []byte("<script>alert(1)</script>"))
		}, badType},
		{"html pretending to be a png", func() *testutil.Resp {
			return upload(app, as, "avatar", "evil.png", "image/png", []byte("<!DOCTYPE html><html></html>"))
		}, badType},
		{"gif", func() *testutil.Resp {
			return upload(app, as, "avatar", "a.gif", "image/gif", []byte("GIF89a\x01\x00\x01\x00"))
		}, badType},
		{"svg", func() *testutil.Resp {
			return upload(app, as, "avatar", "a.svg", "image/svg+xml", []byte(`<svg xmlns="http://www.w3.org/2000/svg"/>`))
		}, badType},
		{"empty file", func() *testutil.Resp { return upload(app, as, "avatar", "empty.png", "image/png", nil) }, badType},
		{"too large", func() *testutil.Resp {
			return upload(app, as, "avatar", "big.png", "image/png", append(pngBytes(t), make([]byte, 2<<20)...))
		}, "The avatar may not be greater than 2 MB."},
		{"way too large", func() *testutil.Resp {
			return upload(app, as, "avatar", "huge.png", "image/png", append(pngBytes(t), make([]byte, 3<<20)...))
		}, "The avatar may not be greater than 2 MB."},
		{"wrong field name", func() *testutil.Resp { return upload(app, as, "photo", "me.png", "image/png", pngBytes(t)) }, "The avatar field is required."},
		{"no file at all", func() *testutil.Resp { return upload(app, as, "", "", "", nil) }, "The avatar field is required."},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := tt.do()

			if r.Code != 422 || r.Data()["avatar"] != tt.want {
				t.Errorf("got %d %s, want 422 %q", r.Code, r.Body, tt.want)
			}
		})
	}

	if u := userByEmail(t, app, student); u.Avatar != nil {
		t.Errorf("a rejected upload changed users.avatar to %v", *u.Avatar)
	}
	if r := upload(app, nil, "avatar", "me.png", "image/png", pngBytes(t)); r.Code != 401 {
		t.Errorf("anonymous upload = %d, want 401", r.Code)
	}
}

func TestOnlyAvatarsAreServedPublicly(t *testing.T) {
	app := testutil.NewApp(t)

	for _, path := range []string{
		"/api/files/avatars/missing-abc.png", // well-formed, no such file
		"/api/files/audio/placeholder.wav",   // exists in F4+, must never be public
		"/api/files/avatars/../audio/x.wav",  // traversal
		"/api/files/avatars/..%2Fsecret.png", // encoded traversal
		"/api/files/avatars/a.png%00.txt",    // NUL
		"/api/files/avatars/UPPER.PNG",       // extension not allowed
		"/api/files/",                        // empty
		"/api/files/avatars/",                // directory
		"/api/files/avatars/x.html",          // wrong type
	} {
		if r := app.Do(http.MethodGet, path, nil); r.Code != 404 {
			t.Errorf("GET %s = %d, want 404", path, r.Code)
		}
	}
}

func TestSecuritySettings(t *testing.T) {
	app := testutil.NewApp(t)

	r := app.Do(http.MethodGet, "/api/settings/security", nil, asUser(app, student))
	if r.Code != 200 || r.Data()["passwordRules"] != "minlength: 8; maxlength: 72;" {
		t.Errorf("security = %d %s", r.Code, r.Body)
	}
}

func TestUpdatePassword(t *testing.T) {
	app := testutil.NewApp(t)

	deviceB := app.Login(student)
	deviceA := app.Login(student) // the newer login is the only one that still works
	asA := testutil.WithCookies(deviceA...)

	change := func(current, pw, confirm string) *testutil.Resp {
		return app.Do(http.MethodPut, "/api/settings/password",
			map[string]any{"current_password": current, "password": pw, "password_confirmation": confirm}, asA)
	}

	if r := change("wrong", "newpassword1", "newpassword1"); r.Code != 422 || r.Data()["current_password"] != "The password is incorrect." {
		t.Errorf("wrong current = %d %s", r.Code, r.Body)
	}
	if r := change("password123", "short", "short"); r.Code != 422 || r.Data()["password"] == nil {
		t.Errorf("short = %d %s", r.Code, r.Body)
	}
	if r := change("password123", "newpassword1", "different1"); r.Code != 422 || r.Data()["password_confirmation"] == nil {
		t.Errorf("mismatch = %d %s", r.Code, r.Body)
	}

	r := change("password123", "newpassword1", "newpassword1")
	if r.Code != 200 || r.Data()["message"] != "Password updated." || r.Cookie("l2_refresh") == nil || r.Cookie("l2_access") == nil {
		t.Fatalf("change = %d %s", r.Code, r.Body)
	}

	// Every other device is signed out; this browser gets a working session of its own.
	if rr := app.Do(http.MethodPost, "/api/auth/refresh", `{}`, testutil.WithCookies(cookieNamed(deviceB, "l2_refresh"))); rr.Code != 401 {
		t.Errorf("another device's refresh = %d, want 401", rr.Code)
	}
	if rr := app.Do(http.MethodPost, "/api/auth/refresh", `{}`, testutil.WithCookies(r.Cookie("l2_refresh"))); rr.Code != 200 {
		t.Errorf("this browser's new refresh token = %d, want 200", rr.Code)
	}
	if rr := app.Do(http.MethodPost, "/api/auth/login", map[string]any{"email": student, "password": "newpassword1"}); rr.Code != 200 {
		t.Errorf("login with the new password = %d", rr.Code)
	}
	if rr := app.Do(http.MethodPost, "/api/auth/login", map[string]any{"email": student, "password": seed.DevPassword}); rr.Code != 422 {
		t.Errorf("login with the old password = %d, want 422", rr.Code)
	}
}

func TestUpdatePasswordKeepsRememberMe(t *testing.T) {
	app := testutil.NewApp(t)

	login := app.Do(http.MethodPost, "/api/auth/login", map[string]any{"email": student, "password": "password123", "remember": true})
	r := app.Do(http.MethodPut, "/api/settings/password",
		map[string]any{"current_password": "password123", "password": "newpassword1", "password_confirmation": "newpassword1"},
		testutil.WithCookies(login.Result().Cookies()...))

	if c := r.Cookie("l2_refresh"); c == nil || c.MaxAge != 30*24*3600 {
		t.Errorf("refresh cookie after the change = %+v, want the 30-day remember lifetime", c)
	}
}

func TestDestroyProfile(t *testing.T) {
	app := testutil.NewApp(t)
	cookies := app.Login(student)
	as := testutil.WithCookies(cookies...)

	avatar := upload(app, as, "avatar", "me.png", "image/png", pngBytes(t)).Data()["avatar"].(string)
	id := userByEmail(t, app, student).ID

	if r := app.Do(http.MethodDelete, "/api/profile", map[string]any{"password": "wrong"}, as); r.Code != 422 || r.Data()["password"] != "The password is incorrect." {
		t.Errorf("wrong password = %d %s", r.Code, r.Body)
	}
	if r := app.Do(http.MethodDelete, "/api/profile", `{}`, as); r.Code != 422 {
		t.Errorf("no password = %d", r.Code)
	}

	r := app.Do(http.MethodDelete, "/api/profile", map[string]any{"password": "password123"}, as)
	if r.Code != 200 || r.Data()["redirect"] != "/" {
		t.Fatalf("delete = %d %s", r.Code, r.Body)
	}
	if c := r.Cookie("l2_access"); c == nil || c.MaxAge >= 0 {
		t.Error("cookies were not cleared")
	}

	var users, tokens, progress int64
	app.DB.Model(&models.User{}).Where("id = ?", id).Count(&users)
	app.DB.Model(&models.RefreshToken{}).Where("user_id = ?", id).Count(&tokens)
	app.DB.Model(&models.LessonProgress{}).Where("user_id = ?", id).Count(&progress)
	if users+tokens+progress != 0 {
		t.Errorf("rows left after deleting the account: users=%d refresh_tokens=%d lesson_progress=%d", users, tokens, progress)
	}
	if rr := app.Do(http.MethodGet, avatar, nil); rr.Code != 404 {
		t.Errorf("the avatar file survived the account: %d", rr.Code)
	}
	if me := app.Do(http.MethodGet, "/api/auth/me", nil, as); me.Data()["user"] != nil {
		t.Error("the deleted user can still authenticate")
	}
}
