package server_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-faker/faker/v4"
	"github.com/labstack/echo/v4"
	"github.com/masraga/golang-echo-boilerplate/generated/api"
	"github.com/masraga/golang-echo-boilerplate/internal/app/backend/server"
	"github.com/masraga/golang-echo-boilerplate/internal/crypto"
	"github.com/masraga/golang-echo-boilerplate/internal/service"
	"github.com/masraga/golang-echo-boilerplate/internal/service/auth"
	"github.com/masraga/golang-echo-boilerplate/internal/testutil"
	"go.uber.org/mock/gomock"
)

func TestServer_RegisterPhoneNumber(t *testing.T) {
	e := echo.New()

	var (
		expectedId      string = faker.Word()
		expectedOtpCode string = "123456"
		firebaseId             = "fcm-registration-token"
	)

	type args struct {
		input api.CreateNewAccountRequest
	}

	type fields struct {
		AuthService   *auth.MockAuthServiceInterface
		CryptoService *crypto.MockCryptoServiceInterface
	}

	type test struct {
		name     string
		args     args
		fields   fields
		expected testutil.HttpResult
		mock     func(ctx echo.Context, tt *test, ctrl *gomock.Controller)
	}

	tests := []test{
		{
			name: "test success endpoint",
			args: args{
				input: api.CreateNewAccountRequest{
					PhoneNo:    "081234567890",
					FirebaseId: firebaseId,
				},
			},
			mock: func(ctx echo.Context, tt *test, ctrl *gomock.Controller) {
				mockCryptoService := crypto.NewMockCryptoServiceInterface(ctrl)
				mockCryptoService.EXPECT().
					Decrypt(ctx.Request().Context(), crypto.DecryptInput{
						HashCode: tt.args.input.PhoneNo,
					}).
					Return(crypto.DecryptOutput{Result: tt.args.input.PhoneNo}, nil)

				mockAuthService := auth.NewMockAuthServiceInterface(ctrl)
				mockAuthService.EXPECT().
					CreateNewAccount(ctx.Request().Context(), auth.CreateNewAccountInput{
						PhoneNo:    tt.args.input.PhoneNo,
						FirebaseId: stringPointer(tt.args.input.FirebaseId),
					}).
					Return(auth.CreateNewAccountOutput{
						Id:      expectedId,
						OtpCode: expectedOtpCode,
					}, nil)
				tt.fields.AuthService = mockAuthService
				tt.fields.CryptoService = mockCryptoService

				result, _ := json.Marshal(api.CreateNewAccountResponse{
					Id:      expectedId,
					OtpCode: expectedOtpCode,
				})
				tt.expected = testutil.HttpResult{
					Code: http.StatusCreated,
					Body: string(result),
				}
			},
		},
		{
			name: "test success when user already registered",
			args: args{
				input: api.CreateNewAccountRequest{
					PhoneNo:    "081234567890",
					FirebaseId: firebaseId,
				},
			},
			mock: func(ctx echo.Context, tt *test, ctrl *gomock.Controller) {
				mockCryptoService := crypto.NewMockCryptoServiceInterface(ctrl)
				mockCryptoService.EXPECT().
					Decrypt(ctx.Request().Context(), crypto.DecryptInput{
						HashCode: tt.args.input.PhoneNo,
					}).
					Return(crypto.DecryptOutput{Result: tt.args.input.PhoneNo}, nil)

				mockAuthService := auth.NewMockAuthServiceInterface(ctrl)
				mockAuthService.EXPECT().
					CreateNewAccount(ctx.Request().Context(), auth.CreateNewAccountInput{
						PhoneNo:    tt.args.input.PhoneNo,
						FirebaseId: stringPointer(tt.args.input.FirebaseId),
					}).
					Return(auth.CreateNewAccountOutput{
						Id:      expectedId,
						OtpCode: expectedOtpCode,
					}, nil)
				tt.fields.AuthService = mockAuthService
				tt.fields.CryptoService = mockCryptoService

				result, _ := json.Marshal(api.CreateNewAccountResponse{
					Id:      expectedId,
					OtpCode: expectedOtpCode,
				})
				tt.expected = testutil.HttpResult{
					Code: http.StatusCreated,
					Body: string(result),
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			body, _ := json.Marshal(tt.args.input)
			req := httptest.NewRequest(
				http.MethodPost,
				"/api/v1/auth/register/phone",
				strings.NewReader(string(body)),
			)
			req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
			rec := httptest.NewRecorder()
			context := e.NewContext(req, rec)
			if tt.mock != nil {
				tt.mock(context, &tt, ctrl)
			}

			svc := server.NewServer(server.ServerOpts{
				Service: &service.Service{
					AuthService:   tt.fields.AuthService,
					CryptoService: tt.fields.CryptoService,
				},
			})
			svc.RegisterPhoneNumber(context)

			testutil.RequireHttpResultJson(t, tt.expected, rec)
		})
	}
}

func stringPointer(value string) *string {
	return &value
}
