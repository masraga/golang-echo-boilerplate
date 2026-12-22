package fflag

import (
	"go.yaml.in/yaml/v3"
)

type FFlagOpts struct {
	Flag Flag
}

type FFlag struct {
	Flag Flag
}

func NewFFlag(opts FFlagOpts) *FFlag {
	return &FFlag{
		Flag: opts.Flag,
	}
}

func (f *FFlag) readFlag() (output map[string]bool) {
	if err := yaml.Unmarshal([]byte(f.Flag), &output); err != nil {
		panic("please add FEATURE_FLAG key on your environtment variable")
	}
	return output
}

func (f *FFlag) GetBoolOrFalse(key string) bool {
	fl := f.readFlag()
	bo, ok := fl[key]
	if !ok {
		return false
	}
	return bo
}
