package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/phihdn/golink/internal/service"
	"github.com/phihdn/golink/internal/service/mocks"
	"github.com/phihdn/golink/pkg/validator"
)

func TestShortenLink_CreateShortenLink(t *testing.T) {
	t.Parallel()

	const (
		invalidInput = `{"error":"Invalid Input"}`
		invalidURL   = `{"error":"Invalid Input","details":["url is invalid (url)"]}`
		invalidExp   = `{"error":"Invalid Input","details":["exp is invalid (%s)"]}`
		successBody  = `{"code":"abc1234","message":"Shorten URL generated successfully!"}`
	)

	testCases := []struct {
		name         string
		body         string
		setup        func(ctx context.Context, svc *mocks.ShortenUrl)
		expectedCode int
		expectedBody string
		expectedLog  string
	}{
		{
			name: "success with max exp of 7 days",
			body: `{"exp":604800,"url":"https://example.com"}`,
			setup: func(ctx context.Context, svc *mocks.ShortenUrl) {
				svc.EXPECT().
					CreateShortenLink(ctx, "https://example.com", 604800*time.Second).
					Return("abc1234", nil)
			},
			expectedCode: http.StatusOK,
			expectedBody: successBody,
		},
		{
			name: "success without exp",
			body: `{"url":"https://example.com"}`,
			setup: func(ctx context.Context, svc *mocks.ShortenUrl) {
				svc.EXPECT().
					CreateShortenLink(ctx, "https://example.com", time.Duration(0)).
					Return("abc1234", nil)
			},
			expectedCode: http.StatusOK,
			expectedBody: successBody,
		},
		{
			name:         "malformed body",
			body:         `{"url":`,
			expectedCode: http.StatusBadRequest,
			expectedBody: invalidInput,
		},
		{
			name:         "missing url",
			body:         `{"exp":10}`,
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"error":"Invalid Input","details":["url is invalid (required)"]}`,
		},
		{
			name:         "relative url",
			body:         `{"url":"/just/a/path"}`,
			expectedCode: http.StatusBadRequest,
			expectedBody: invalidURL,
		},
		{
			name:         "missing host",
			body:         `{"url":"https://"}`,
			expectedCode: http.StatusBadRequest,
			expectedBody: invalidURL,
		},
		{
			name:         "negative exp",
			body:         `{"exp":-1,"url":"https://example.com"}`,
			expectedCode: http.StatusBadRequest,
			expectedBody: fmt.Sprintf(invalidExp, "gte"),
		},
		{
			name:         "exp too large",
			body:         `{"exp":604801,"url":"https://example.com"}`,
			expectedCode: http.StatusBadRequest,
			expectedBody: fmt.Sprintf(invalidExp, "lte"),
		},
		{
			name:         "every field invalid",
			body:         `{"exp":-1,"url":"nope"}`,
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"error":"Invalid Input","details":["exp is invalid (gte)","url is invalid (url)"]}`,
		},
		{
			name: "service error",
			body: `{"url":"https://example.com"}`,
			setup: func(ctx context.Context, svc *mocks.ShortenUrl) {
				svc.EXPECT().
					CreateShortenLink(ctx, "https://example.com", time.Duration(0)).
					Return("", errors.New("redis down"))
			},
			expectedCode: http.StatusInternalServerError,
			expectedBody: `{"error":"Internal Server Error"}`,
			expectedLog:  "create shorten link failed",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx, logs := newLoggedContext(t)
			svc := mocks.NewShortenUrl(t)
			if tc.setup != nil {
				tc.setup(ctx, svc)
			}

			req := httptest.NewRequest(http.MethodPost, "/v1/links/shorten", strings.NewReader(tc.body)).
				WithContext(ctx)
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			rec := httptest.NewRecorder()
			e := echo.New()
			e.Validator = validator.New()
			c := e.NewContext(req, rec)

			err := NewShortenLink(svc).CreateShortenLink(c)

			assert.NoError(t, err)
			assert.Equal(t, tc.expectedCode, rec.Code)
			assert.JSONEq(t, tc.expectedBody, rec.Body.String())
			assertErrorLog(t, logs, tc.expectedLog, "redis down")
		})
	}
}

func TestShortenLink_Redirect(t *testing.T) {
	t.Parallel()

	const longURL = "https://example.com/a/long/path"

	testCases := []struct {
		name             string
		code             string
		setup            func(ctx context.Context, svc *mocks.ShortenUrl)
		expectedCode     int
		expectedLocation string
		expectedBody     string
		expectedLog      string
	}{
		{
			name: "found",
			code: "abc1234",
			setup: func(ctx context.Context, svc *mocks.ShortenUrl) {
				svc.EXPECT().GetUrlFromCode(ctx, "abc1234").Return(longURL, nil).Once()
			},
			expectedCode:     http.StatusFound,
			expectedLocation: longURL,
		},
		{
			name: "not found",
			code: "abc1234",
			setup: func(ctx context.Context, svc *mocks.ShortenUrl) {
				svc.EXPECT().
					GetUrlFromCode(ctx, "abc1234").
					Return("", service.ErrLinkNotFound).
					Once()
			},
			expectedCode: http.StatusNotFound,
			expectedBody: `{"error":"Not Found"}`,
		},
		{
			name: "service error",
			code: "abc1234",
			setup: func(ctx context.Context, svc *mocks.ShortenUrl) {
				svc.EXPECT().
					GetUrlFromCode(ctx, "abc1234").
					Return("", errors.New("redis down")).
					Once()
			},
			expectedCode: http.StatusInternalServerError,
			expectedBody: `{"error":"Internal Server Error"}`,
			expectedLog:  "get url from code failed",
		},
		{
			name:         "empty code",
			code:         "",
			expectedCode: http.StatusBadRequest,
			expectedBody: `{"error":"Invalid Input"}`,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx, logs := newLoggedContext(t)
			svc := mocks.NewShortenUrl(t)
			if tc.setup != nil {
				tc.setup(ctx, svc)
			}

			req := httptest.NewRequest(http.MethodGet, "/v1/links/redirect/"+tc.code, nil).
				WithContext(ctx)
			rec := httptest.NewRecorder()
			c := echo.New().NewContext(req, rec)
			c.SetPathValues(echo.PathValues{{Name: "code", Value: tc.code}})

			require.NoError(t, NewShortenLink(svc).Redirect(c))

			assert.Equal(t, tc.expectedCode, rec.Code)
			assert.Equal(t, tc.expectedLocation, rec.Header().Get(echo.HeaderLocation))
			if tc.expectedBody != "" {
				assert.JSONEq(t, tc.expectedBody, rec.Body.String())
			}
			assertErrorLog(t, logs, tc.expectedLog, "redis down")
		})
	}
}
