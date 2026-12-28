/*
 *  Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
 *
 *  Licensed under the Apache License, Version 2.0 (the "License");
 *  you may not use this file except in compliance with the License.
 *  You may obtain a copy of the License at
 *
 *       http://www.apache.org/licenses/LICENSE-2.0
 *
 *  Unless required by applicable law or agreed to in writing, software
 *  distributed under the License is distributed on an "AS IS" BASIS,
 *  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 *  See the License for the specific language governing permissions and
 *  limitations under the License.
 */

package collector

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/agiledragon/gomonkey/v2"
	"github.com/stretchr/testify/assert"

	"github.com/huawei/csm/v2/provider/cmicore"
	"github.com/huawei/csm/v2/provider/constants"
	clientSet "github.com/huawei/csm/v2/server/prometheus-exporter/clientset"
)

func Test_parsePVStorageIDGetName(t *testing.T) {
	// arrange
	mockInDataKey := ""
	mockMetricsName := ""
	mockInData := map[string]string{
		"NAME": "fake_name",
		"ID":   "fake_data",
	}

	// action
	got := parsePVStorageID(mockInDataKey, mockMetricsName, mockInData)

	// assert
	if !reflect.DeepEqual(got, "fake_data") {
		t.Errorf("parseStorageData() got = %v, want %v", got, "fake_data")
	}
}

func Test_parsePVStorageIDGetObjectName(t *testing.T) {
	// arrange
	mockInDataKey := ""
	mockMetricsName := ""
	mockInData := map[string]string{
		"ObjectName": "fake_name",
		"ObjectId":   "fake_data",
	}

	// action
	got := parsePVStorageID(mockInDataKey, mockMetricsName, mockInData)

	// assert
	if !reflect.DeepEqual(got, "fake_data") {
		t.Errorf("parseStorageData() got = %v, want %v", got, "fake_data")
	}
}

func Test_parsePVCapacityUsageSan(t *testing.T) {
	// arrange
	mockInDataKey := ""
	mockMetricsName := ""
	mockInData := map[string]string{
		"sbcStorageType": "oceanstor-san",
		"CAPACITY":       "100",
		"ALLOCCAPACITY":  "10",
	}

	// action
	got := parsePVCapacityUsage(mockInDataKey, mockMetricsName, mockInData)
	want := "10"

	// assert
	if !reflect.DeepEqual(got, want) {
		t.Errorf("parseStorageData() got = %v, want %v", got, want)
	}
}

func TestPvTypePrometheusMetrics_Namespace(t *testing.T) {
	// arrange & act & assert
	metrics, ok := pvTypePrometheusMetrics["namespace"]
	assert.True(t, ok, "namespace should be in pvTypePrometheusMetrics")
	assert.Len(t, metrics, 23)
}

func TestParseNamespaceData_FusionStorageNas(t *testing.T) {
	// arrange
	data := map[string]string{
		"sbcStorageType": "fusionstorage-nas",
		"ID":             "35",
		"30001":          "1024",
	}
	// act
	result := parseNamespaceData("30001", "namespace_nfs_read_bandwidth", data)
	// assert
	assert.Equal(t, "1024", result)
}

func TestParseNamespaceData_SkipNonFusionStorage(t *testing.T) {
	// arrange
	data := map[string]string{
		"sbcStorageType": "oceanstor-nas",
		"ID":             "10",
		"30001":          "1024",
	}
	// act
	result := parseNamespaceData("30001", "namespace_nfs_read_bandwidth", data)
	// assert
	assert.Equal(t, skipReportValue, result)
}

func TestParseNamespaceData_EmptyData(t *testing.T) {
	// arrange
	data := map[string]string{}
	// act
	result := parseNamespaceData("30001", "namespace_nfs_read_bandwidth", data)
	// assert
	assert.Equal(t, "", result)
}

func TestParsePVStorageID_WithLowercaseId(t *testing.T) {
	// arrange — defensive fallback for lowercase id
	data := map[string]string{
		"id": "35",
	}
	// act
	result := parsePVStorageID("ID", "", data)
	// assert
	assert.Equal(t, "35", result)
}

func TestParsePVCapacityUsage_FusionStorageNas(t *testing.T) {
	// arrange
	data := map[string]string{
		"sbcStorageType":  "fusionstorage-nas",
		"SPACE_USED_RATE": "29",
	}
	// act
	result := parsePVCapacityUsage("", "", data)
	// assert
	assert.Equal(t, "29", result)
}

func TestParseVstoreIDWithDefault(t *testing.T) {
	tests := []struct {
		name   string
		inData map[string]string
		want   string
	}{
		{
			name:   "returns actual vstoreId",
			inData: map[string]string{"vstoreId": "1"},
			want:   "1",
		},
		{
			name:   "empty vstoreId returns default",
			inData: map[string]string{"vstoreId": ""},
			want:   "0",
		},
		{
			name:   "missing vstoreId returns default",
			inData: map[string]string{},
			want:   "0",
		},
		{
			name:   "nil data returns default",
			inData: nil,
			want:   "0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseVstoreIDWithDefault("vstoreId", "", tt.inData)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseVstoreNameWithDefault(t *testing.T) {
	tests := []struct {
		name   string
		inData map[string]string
		want   string
	}{
		{
			name:   "returns actual vstoreName",
			inData: map[string]string{"vstoreName": "tenant_a"},
			want:   "tenant_a",
		},
		{
			name:   "empty vstoreName returns default",
			inData: map[string]string{"vstoreName": ""},
			want:   "System_vStore",
		},
		{
			name:   "missing vstoreName returns default",
			inData: map[string]string{},
			want:   "System_vStore",
		},
		{
			name:   "nil data returns default",
			inData: nil,
			want:   "System_vStore",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parseVstoreNameWithDefault("vstoreName", "", tt.inData)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestPVLabelSliceCentralized_ContainsVstoreLabels(t *testing.T) {
	// assert — centralized label set includes vstore labels
	assert.Contains(t, pvLabelSliceCentralized, "vstore_id")
	assert.Contains(t, pvLabelSliceCentralized, "vstore_name")
}

func TestPVLabelSliceBase_DoesNotContainVstoreLabels(t *testing.T) {
	// assert — distributed label set does NOT include vstore labels
	assert.NotContains(t, pvLabelSliceBase, "vstore_id")
	assert.NotContains(t, pvLabelSliceBase, "vstore_name")
}

func TestPVLabelParseMap_ContainsVstoreLabels(t *testing.T) {
	// assert
	vstoreIDRelation, ok := pvLabelParseMap["vstore_id"]
	assert.True(t, ok, "pvLabelParseMap should contain vstore_id")
	assert.Equal(t, "vstoreId", vstoreIDRelation.parseKey)

	vstoreNameRelation, ok := pvLabelParseMap["vstore_name"]
	assert.True(t, ok, "pvLabelParseMap should contain vstore_name")
	assert.Equal(t, "vstoreName", vstoreNameRelation.parseKey)
}

func TestGetPVLabelSlice(t *testing.T) {
	tests := []struct {
		name          string
		backendName   string
		storageType   string
		getTypeErr    error
		clientSetNil  bool
		coreNil       bool
		wantContains  []string // labels that MUST be present
		wantExcludes  []string // labels that MUST NOT be present
		wantLen       int
	}{
		{
			name:         "centralized storage returns centralized labels with vstore",
			backendName:  "oceanstor-backend",
			storageType:  constants.OceanStorage,
			wantContains: []string{"vstore_id", "vstore_name"},
			wantLen:      len(pvLabelSliceCentralized),
		},
		{
			name:         "fusion storage returns base labels without vstore",
			backendName:  "fusion-backend",
			storageType:  constants.FusionStorage,
			wantContains: []string{"backend", "pv_name"},
			wantExcludes: []string{"vstore_id", "vstore_name"},
			wantLen:      len(pvLabelSliceBase),
		},
		{
			name:         "get storage type error defaults to centralized labels",
			backendName:  "unknown-backend",
			storageType:  "",
			getTypeErr:   fmt.Errorf("backend not found"),
			wantContains: []string{"vstore_id", "vstore_name"},
			wantLen:      len(pvLabelSliceCentralized),
		},
		{
			name:         "nil clientSet defaults to centralized labels",
			backendName:  "any-backend",
			clientSetNil: true,
			wantContains: []string{"vstore_id", "vstore_name"},
			wantLen:      len(pvLabelSliceCentralized),
		},
		{
			name:         "nil Core defaults to centralized labels",
			backendName:  "any-backend",
			coreNil:      true,
			wantContains: []string{"vstore_id", "vstore_name"},
			wantLen:      len(pvLabelSliceCentralized),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// arrange
			mockCore := &cmicore.Core{}
			var mockClientsSet *clientSet.ClientsSet
			if tt.clientSetNil {
				mockClientsSet = nil
			} else if tt.coreNil {
				mockClientsSet = &clientSet.ClientsSet{Core: nil}
			} else {
				mockClientsSet = &clientSet.ClientsSet{Core: mockCore}
			}

			p := gomonkey.NewPatches()
			p.ApplyFuncReturn(clientSet.GetExporterClientSet, mockClientsSet)
			if !tt.clientSetNil && !tt.coreNil {
				p.ApplyMethodReturn(mockCore, "GetStorageType", tt.storageType, tt.getTypeErr)
			}
			defer p.Reset()

			// act
			got := getPVLabelSlice(tt.backendName)

			// assert
			assert.Equal(t, tt.wantLen, len(got), "label slice length mismatch")
			for _, label := range tt.wantContains {
				assert.Contains(t, got, label, "expected label [%s] in result", label)
			}
			for _, label := range tt.wantExcludes {
				assert.NotContains(t, got, label, "unexpected label [%s] in result", label)
			}
		})
	}
}
