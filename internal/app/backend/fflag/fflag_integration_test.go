package fflag_test

import (
	"fmt"
	"testing"

	"github.com/masraga/golang-echo-boilerplate/internal/app/backend/fflag"
	"github.com/stretchr/testify/require"
)

func TestFFlag(t *testing.T) {
	var key = "EngineeringSkipAuthOtp"

	type args struct {
		flag fflag.Flag
	}

	type test struct {
		name string
		args args
		run  func(t *testing.T, tt *test, flag *fflag.FFlag)
	}

	tests := []test{
		{
			name: "must be return skip auth otp true",
			args: args{
				flag: fflag.Flag(fmt.Sprintf("{%s: true}", key)),
			},
			run: func(t *testing.T, tt *test, flag *fflag.FFlag) {
				fl := flag.GetBoolOrFalse(key)
				require.Equal(t, true, fl)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fl := fflag.NewFFlag(fflag.FFlagOpts{
				Flag: tt.args.flag,
			})
			tt.run(t, &tt, fl)
		})
	}
}
