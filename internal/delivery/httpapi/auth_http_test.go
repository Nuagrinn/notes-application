package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"notesapi/internal/domain"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	. "github.com/smartystreets/goconvey/convey"
)

// Mock AuthService для тестирования
type mockAuthService struct {
	signUpResult  int64
	signUpErr     error
	loginResult   loginResponse
	loginErr      error
	refreshResult refreshResponse
	refreshErr    error
	logoutErr     error
	meResult      *domain.User
	meErr         error
}

type loginResponse struct {
	access  string
	refresh string
}

type refreshResponse struct {
	newAccess  string
	newRefresh string
}

func (m *mockAuthService) SignUp(ctx context.Context, email, password string) (int64, error) {
	return m.signUpResult, m.signUpErr
}

func (m *mockAuthService) Login(ctx context.Context, email, password string, now time.Time) (string, string, error) {
	return m.loginResult.access, m.loginResult.refresh, m.loginErr
}

func (m *mockAuthService) Refresh(ctx context.Context, refresh string, now time.Time) (string, string, error) {
	return m.refreshResult.newAccess, m.refreshResult.newRefresh, m.refreshErr
}

func (m *mockAuthService) Logout(ctx context.Context, refresh string) error {
	return m.logoutErr
}

func (m *mockAuthService) Me(ctx context.Context, userID int64) (*domain.User, error) {
	return m.meResult, m.meErr
}

func TestAuthHandlers(t *testing.T) {
	gin.SetMode(gin.TestMode)

	Convey("Дано что у нас есть AuthHandlers", t, func() {
		mockSvc := &mockAuthService{}
		cfg := CookieConfig{
			Domain:      "",
			Secure:      false,
			AccessName:  "access_token",
			RefreshName: "refresh_token",
			AccessTTL:   15 * time.Minute,
			RefreshTTL:  30 * 24 * time.Hour,
		}
		jwtSecret := []byte("test-secret-key")
		handlers := NewAuthHandlers(mockSvc, cfg, jwtSecret)

		Convey("При выполнении signup", func() {
			signupTestCases := []struct {
				name       string
				payload    interface{}
				setupMock  func(*mockAuthService)
				wantStatus int
				wantBody   string
			}{
				{
					name: "успешная регистрация",
					payload: signupReq{
						Email:    "user@example.com",
						Password: "ValidPassword123",
					},
					setupMock: func(m *mockAuthService) {
						m.signUpResult = 1
						m.signUpErr = nil
					},
					wantStatus: http.StatusCreated,
				},
				{
					name:       "невалидный JSON",
					payload:    "invalid json",
					setupMock:  func(m *mockAuthService) {},
					wantStatus: http.StatusBadRequest,
					wantBody:   `{"error":"invalid json"}`,
				},
				{
					name: "короткий пароль",
					payload: signupReq{
						Email:    "user@example.com",
						Password: "short",
					},
					setupMock:  func(m *mockAuthService) {},
					wantStatus: http.StatusBadRequest,
				},
				{
					name: "ошибка сервиса",
					payload: signupReq{
						Email:    "user@example.com",
						Password: "ValidPassword123",
					},
					setupMock: func(m *mockAuthService) {
						m.signUpResult = 0
						m.signUpErr = domain.ErrEmailTaken
					},
					wantStatus: http.StatusBadRequest,
				},
			}

			for _, tc := range signupTestCases {
				Convey("Когда "+tc.name, func() {
					tc.setupMock(mockSvc)

					body, _ := json.Marshal(tc.payload)
					req := httptest.NewRequest(http.MethodPost, "/auth/signup", bytes.NewBuffer(body))
					req.Header.Set("Content-Type", "application/json")
					rec := httptest.NewRecorder()

					r := gin.New()
					r.POST("/auth/signup", handlers.signup)
					r.ServeHTTP(rec, req)

					Convey("Тогда статус должен быть корректным", func() {
						So(rec.Code, ShouldEqual, tc.wantStatus)
					})

					if tc.wantBody != "" {
						Convey("И тело ответа должно быть корректным", func() {
							So(rec.Body.String(), ShouldEqual, tc.wantBody)
						})
					}
				})
			}
		})

		Convey("При выполнении login", func() {
			loginTestCases := []struct {
				name       string
				payload    interface{}
				setupMock  func(*mockAuthService)
				wantStatus int
				wantBody   string
			}{
				{
					name: "успешный логин",
					payload: loginReq{
						Email:    "user@example.com",
						Password: "ValidPassword123",
					},
					setupMock: func(m *mockAuthService) {
						m.loginResult = loginResponse{
							access:  "access-token",
							refresh: "refresh-token",
						}
						m.loginErr = nil
					},
					wantStatus: http.StatusOK,
				},
				{
					name:       "невалидный JSON",
					payload:    "invalid json",
					setupMock:  func(m *mockAuthService) {},
					wantStatus: http.StatusBadRequest,
					wantBody:   `{"error":"invalid json"}`,
				},
				{
					name: "неверные креденшалы",
					payload: loginReq{
						Email:    "user@example.com",
						Password: "WrongPassword",
					},
					setupMock: func(m *mockAuthService) {
						m.loginErr = domain.ErrBadCredentials
					},
					wantStatus: http.StatusUnauthorized,
					wantBody:   `{"error":"bad credentials"}`,
				},
				{
					name: "внутренняя ошибка сервиса",
					payload: loginReq{
						Email:    "user@example.com",
						Password: "ValidPassword123",
					},
					setupMock: func(m *mockAuthService) {
						m.loginErr = errors.New("database error")
					},
					wantStatus: http.StatusInternalServerError,
					wantBody:   `{"error":"internal"}`,
				},
			}

			for _, tc := range loginTestCases {
				Convey("Когда "+tc.name, func() {
					tc.setupMock(mockSvc)

					body, _ := json.Marshal(tc.payload)
					req := httptest.NewRequest(http.MethodPost, "/auth/login", bytes.NewBuffer(body))
					req.Header.Set("Content-Type", "application/json")
					rec := httptest.NewRecorder()

					r := gin.New()
					r.POST("/auth/login", handlers.login)
					r.ServeHTTP(rec, req)

					Convey("Тогда статус должен быть корректным", func() {
						So(rec.Code, ShouldEqual, tc.wantStatus)
					})

					if tc.wantBody != "" {
						Convey("И тело ответа должно быть корректным", func() {
							So(rec.Body.String(), ShouldEqual, tc.wantBody)
						})
					}

					if tc.wantStatus == http.StatusOK {
						Convey("И должны быть установлены cookies", func() {
							cookies := rec.Result().Cookies()
							cookieNames := make(map[string]bool)
							for _, cookie := range cookies {
								cookieNames[cookie.Name] = true
							}
							So(cookieNames["access_token"], ShouldBeTrue)
							So(cookieNames["refresh_token"], ShouldBeTrue)
						})
					}
				})
			}
		})

		Convey("При выполнении refresh", func() {
			refreshTestCases := []struct {
				name        string
				cookieValue string
				setupMock   func(*mockAuthService)
				wantStatus  int
				wantBody    string
			}{
				{
					name:        "успешный refresh",
					cookieValue: "valid-refresh-token",
					setupMock: func(m *mockAuthService) {
						m.refreshResult = refreshResponse{
							newAccess:  "new-access-token",
							newRefresh: "new-refresh-token",
						}
						m.refreshErr = nil
					},
					wantStatus: http.StatusOK,
				},
				{
					name:        "отсутствует refresh cookie",
					cookieValue: "",
					setupMock:   func(m *mockAuthService) {},
					wantStatus:  http.StatusUnauthorized,
					wantBody:    `{"error":"no refresh"}`,
				},
				{
					name:        "невалидный refresh токен",
					cookieValue: "invalid-token",
					setupMock: func(m *mockAuthService) {
						m.refreshErr = domain.ErrBadCredentials
					},
					wantStatus: http.StatusUnauthorized,
					wantBody:   `{"error":"invalid refresh"}`,
				},
			}

			for _, tc := range refreshTestCases {
				Convey("Когда "+tc.name, func() {
					tc.setupMock(mockSvc)

					req := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
					if tc.cookieValue != "" {
						req.AddCookie(&http.Cookie{
							Name:  "refresh_token",
							Value: tc.cookieValue,
						})
					}
					rec := httptest.NewRecorder()

					r := gin.New()
					r.POST("/auth/refresh", handlers.refresh)
					r.ServeHTTP(rec, req)

					Convey("Тогда статус должен быть корректным", func() {
						So(rec.Code, ShouldEqual, tc.wantStatus)
					})

					if tc.wantBody != "" {
						Convey("И тело ответа должно быть корректным", func() {
							So(rec.Body.String(), ShouldEqual, tc.wantBody)
						})
					}

					if tc.wantStatus == http.StatusOK {
						Convey("И должны быть установлены новые cookies", func() {
							cookies := rec.Result().Cookies()
							cookieNames := make(map[string]bool)
							for _, cookie := range cookies {
								cookieNames[cookie.Name] = true
							}
							So(cookieNames["access_token"], ShouldBeTrue)
							So(cookieNames["refresh_token"], ShouldBeTrue)
						})
					}
				})
			}
		})

		Convey("При выполнении logout", func() {
			logoutTestCases := []struct {
				name        string
				cookieValue string
				setupMock   func(*mockAuthService)
				wantStatus  int
			}{
				{
					name:        "успешный logout с токеном",
					cookieValue: "valid-refresh-token",
					setupMock: func(m *mockAuthService) {
						m.logoutErr = nil
					},
					wantStatus: http.StatusNoContent,
				},
				{
					name:        "logout без токена",
					cookieValue: "",
					setupMock:   func(m *mockAuthService) {},
					wantStatus:  http.StatusNoContent,
				},
				{
					name:        "ошибка при logout",
					cookieValue: "valid-refresh-token",
					setupMock: func(m *mockAuthService) {
						m.logoutErr = errors.New("database error")
					},
					wantStatus: http.StatusNoContent, // Ошибки игнорируются
				},
			}

			for _, tc := range logoutTestCases {
				Convey("Когда "+tc.name, func() {
					tc.setupMock(mockSvc)

					req := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
					if tc.cookieValue != "" {
						req.AddCookie(&http.Cookie{
							Name:  "refresh_token",
							Value: tc.cookieValue,
						})
					}
					rec := httptest.NewRecorder()

					r := gin.New()
					r.POST("/auth/logout", handlers.logout)
					r.ServeHTTP(rec, req)

					Convey("Тогда статус должен быть OK", func() {
						So(rec.Code, ShouldEqual, tc.wantStatus)
					})

					Convey("И cookies должны быть очищены", func() {
						cookies := rec.Result().Cookies()
						for _, cookie := range cookies {
							if cookie.Name == "access_token" || cookie.Name == "refresh_token" {
								So(cookie.MaxAge, ShouldEqual, -1)
							}
						}
					})
				})
			}
		})

		Convey("При выполнении me", func() {
			meTestCases := []struct {
				name       string
				userID     int64
				setupMock  func(*mockAuthService)
				wantStatus int
				wantBody   string
			}{
				{
					name:   "успешное получение информации о пользователе",
					userID: 1,
					setupMock: func(m *mockAuthService) {
						m.meResult = &domain.User{
							ID:    1,
							Email: "user@example.com",
							Role:  "user",
						}
						m.meErr = nil
					},
					wantStatus: http.StatusOK,
					wantBody:   `{"email":"user@example.com","id":1,"role":"user"}`,
				},
				{
					name:   "ошибка получения информации о пользователе",
					userID: 999,
					setupMock: func(m *mockAuthService) {
						m.meResult = nil
						m.meErr = domain.ErrNotFound
					},
					wantStatus: http.StatusUnauthorized,
					wantBody:   `{"error":"unauthorized"}`,
				},
			}

			for _, tc := range meTestCases {
				Convey("Когда "+tc.name, func() {
					tc.setupMock(mockSvc)

					req := httptest.NewRequest(http.MethodGet, "/me", nil)
					rec := httptest.NewRecorder()

					r := gin.New()
					r.Use(func(c *gin.Context) {
						c.Set("user_id", tc.userID) // Имитируем middleware
						c.Next()
					})
					r.GET("/me", handlers.me)
					r.ServeHTTP(rec, req)

					Convey("Тогда статус должен быть корректным", func() {
						So(rec.Code, ShouldEqual, tc.wantStatus)
					})

					if tc.wantBody != "" {
						Convey("И тело ответа должно быть корректным", func() {
							So(rec.Body.String(), ShouldEqual, tc.wantBody)
						})
					}
				})
			}
		})
	})
}
