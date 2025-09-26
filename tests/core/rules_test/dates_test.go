package rules_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/rules"
)

const layout = "2006-01-02"

func TestDateFamily(t *testing.T) {
	if ok, _ := rules.DateRule[*testCtx](layout)(&testCtx{}, []string{"2024-05-01"}); !ok {
		t.Fatal("date pass")
	}
	if ok, _ := rules.After[*testCtx](layout, "2024-01-01")(&testCtx{}, []string{"2024-06-01"}); !ok {
		t.Fatal("after pass")
	}
	if ok, _ := rules.AfterOrEqual[*testCtx](layout, "2024-01-01")(&testCtx{}, []string{"2024-01-01"}); !ok {
		t.Fatal("after_or_equal pass")
	}
	if ok, _ := rules.Before[*testCtx](layout, "2024-12-31")(&testCtx{}, []string{"2024-01-01"}); !ok {
		t.Fatal("before pass")
	}
	if ok, _ := rules.BeforeOrEqual[*testCtx](layout, "2024-01-01")(&testCtx{}, []string{"2024-01-01"}); !ok {
		t.Fatal("before_or_equal pass")
	}
	if ok, _ := rules.DateEquals[*testCtx](layout, "2024-05-01")(&testCtx{}, []string{"2024-05-01"}); !ok {
		t.Fatal("date_equals pass")
	}
	ctx := &testCtx{fields: map[string][]string{"other": {"2024-05-01"}}}
	if ok, _ := rules.DifferentDateField[*testCtx]("other", getFieldAdapter[*testCtx](ctx.get), layout)(
		&testCtx{}, []string{"2024-05-02"},
	); !ok {
		t.Fatal("different_date pass")
	}
	if ok, _ := rules.Timezone[*testCtx]()(&testCtx{}, []string{"UTC"}); !ok {
		t.Fatal("timezone pass")
	}
}
