/*
Copyright 2026 The Karmada Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package thirdparty

import (
	"fmt"
	"testing"

	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"

	workv1alpha2 "github.com/karmada-io/karmada/pkg/apis/work/v1alpha2"
)

func TestKyvernoAggregatedReady(t *testing.T) {
	interpreter := NewConfigurableInterpreter()
	for _, kind := range []string{"Policy", "ClusterPolicy"} {
		for _, tc := range []struct {
			members []string
			want    bool
		}{
			{[]string{`{"ready":true}`, `{"ready":true}`}, true},
			{[]string{`{"ready":false}`, `{"ready":true}`}, false},
			{[]string{`{"ready":true}`, `{"ready":false}`}, false},
			{[]string{`{"ready":true}`, ""}, false},
			{[]string{"", `{"ready":true}`}, false},
		} {
			var items []workv1alpha2.AggregatedStatusItem
			for i, status := range tc.members {
				item := workv1alpha2.AggregatedStatusItem{ClusterName: fmt.Sprintf("member%d", i+1)}
				if status != "" {
					item.Status = &runtime.RawExtension{Raw: []byte(status)}
				}
				items = append(items, item)
			}
			obj := &unstructured.Unstructured{Object: map[string]interface{}{"apiVersion": "kyverno.io/v1", "kind": kind, "metadata": map[string]interface{}{"name": "p"}}}
			out, _, err := interpreter.AggregateStatus(obj, items)
			if err != nil {
				t.Fatal(err)
			}
			if got, _, _ := unstructured.NestedBool(out.Object, "status", "ready"); got != tc.want {
				t.Errorf("%s %q: ready = %v, want %v", kind, tc.members, got, tc.want)
			}
		}
	}
}
