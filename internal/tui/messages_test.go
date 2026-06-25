package tui

import (
	"errors"
	"reflect"
	"testing"

	"github.com/issy20/chat-grove/internal/domain"
	"github.com/issy20/chat-grove/internal/provider"

	"github.com/stretchr/testify/assert"
)

func TestMessages_ZeroValues(t *testing.T) {
	var (
		cr  chatReplyMsg
		ce  chatErrorMsg
		sd  summaryDoneMsg
		se  summaryErrorMsg
		svd saveDoneMsg
		sve saveErrorMsg
		fe  flashExpireMsg
	)
	assert.Equal(t, uint64(0), cr.Token)
	assert.Equal(t, provider.ChatResponse{}, cr.Resp)
	assert.Equal(t, uint64(0), ce.Token)
	assert.Nil(t, ce.Err)
	assert.Equal(t, uint64(0), sd.Token)
	assert.Equal(t, domain.NodeID(0), sd.Target)
	assert.Equal(t, "", sd.Text)
	assert.Equal(t, uint64(0), se.Token)
	assert.Equal(t, domain.NodeID(0), se.Target)
	assert.Nil(t, se.Err)
	assert.Equal(t, uint64(0), svd.Token)
	assert.Equal(t, uint64(0), sve.Token)
	assert.Nil(t, sve.Err)
	assert.Equal(t, flashExpireMsg{}, fe)
}

func TestMessages_FieldTypes(t *testing.T) {
	cases := []struct {
		name string
		v    interface{}
		want map[string]reflect.Kind
	}{
		{"chatReplyMsg", chatReplyMsg{}, map[string]reflect.Kind{"Token": reflect.Uint64, "Resp": reflect.Struct}},
		{"summaryDoneMsg", summaryDoneMsg{}, map[string]reflect.Kind{"Token": reflect.Uint64, "Target": reflect.Int, "Text": reflect.String}},
		{"saveErrorMsg", saveErrorMsg{}, map[string]reflect.Kind{"Token": reflect.Uint64, "Err": reflect.Interface}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			tp := reflect.TypeOf(tc.v)
			for fname, want := range tc.want {
				f, ok := tp.FieldByName(fname)
				assert.True(t, ok, "field %s missing", fname)
				assert.Equal(t, want, f.Type.Kind(), "field %s kind", fname)
			}
		})
	}
}

func TestMessages_PopulatedValues(t *testing.T) {
	resp := provider.ChatResponse{Reply: "hi", SessionTitle: "ML"}
	cr := chatReplyMsg{Token: 7, Resp: resp}
	assert.Equal(t, uint64(7), cr.Token)
	assert.Equal(t, "hi", cr.Resp.Reply)
	assert.Equal(t, "ML", cr.Resp.SessionTitle)

	err := errors.New("boom")
	se := summaryErrorMsg{Token: 3, Target: 5, Err: err}
	assert.Equal(t, domain.NodeID(5), se.Target)
	assert.Same(t, err, se.Err)
}
