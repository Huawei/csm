/*
 Copyright (c) Huawei Technologies Co., Ltd. 2024-2024. All rights reserved.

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

package resourcetopology

import (
	"reflect"
	"testing"

	coreV1 "k8s.io/api/core/v1"
	metaV1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	apiXuanwuV1 "github.com/huawei/csm/v2/client/apis/xuanwu/v1"
)

func TestDeleteTag_AbsentAndEmpty(t *testing.T) {
	missing := apiXuanwuV1.Tag{ResourceInfo: apiXuanwuV1.ResourceInfo{TypeMeta: metaV1.TypeMeta{Kind: "Pod"}, Name: "missing"}}
	if got := deleteTag(nil, missing); len(got) != 0 {
		t.Fatalf("expected empty slice for nil input, got %+v", got)
	}

	tagA := apiXuanwuV1.Tag{ResourceInfo: apiXuanwuV1.ResourceInfo{TypeMeta: metaV1.TypeMeta{Kind: "Pod"}, Name: "pod-a"}}
	tagB := apiXuanwuV1.Tag{ResourceInfo: apiXuanwuV1.ResourceInfo{TypeMeta: metaV1.TypeMeta{Kind: "Pod"}, Name: "pod-b"}}
	tags := []apiXuanwuV1.Tag{tagA, tagB}

	if got := deleteTag(tags, missing); !reflect.DeepEqual(got, []apiXuanwuV1.Tag{tagA, tagB}) {
		t.Fatalf("expected unchanged tags when target absent, got %+v", got)
	}

	if got := deleteTag(tags, tagA); !reflect.DeepEqual(got, []apiXuanwuV1.Tag{tagB}) {
		t.Fatalf("expected [tagB] after deleting tagA, got %+v", got)
	}
	if !reflect.DeepEqual(tags, []apiXuanwuV1.Tag{tagA, tagB}) {
		t.Fatalf("expected original slice not mutated in place, got %+v", tags)
	}
}

func TestFilterAvailablePvcInPod_IgnoresNonPvcMounts(t *testing.T) {
	pod := &coreV1.Pod{
		Spec: coreV1.PodSpec{
			Volumes: []coreV1.Volume{
				{Name: "kube-api-access", VolumeSource: coreV1.VolumeSource{EmptyDir: &coreV1.EmptyDirVolumeSource{}}},
				{Name: "data-vol", VolumeSource: coreV1.VolumeSource{PersistentVolumeClaim: &coreV1.PersistentVolumeClaimVolumeSource{ClaimName: "my-pvc"}}},
			},
			Containers: []coreV1.Container{
				{
					Name: "app",
					VolumeMounts: []coreV1.VolumeMount{
						{Name: "kube-api-access", MountPath: "/var/run/secrets"},
						{Name: "data-vol", MountPath: "/data"},
					},
				},
				{
					Name: "sidecar-no-pvc",
					VolumeMounts: []coreV1.VolumeMount{
						{Name: "kube-api-access", MountPath: "/var/run/secrets"},
					},
				},
			},
		},
		Status: coreV1.PodStatus{
			ContainerStatuses: []coreV1.ContainerStatus{
				{Name: "app", State: coreV1.ContainerState{Running: &coreV1.ContainerStateRunning{}}},
				{Name: "sidecar-no-pvc", State: coreV1.ContainerState{Waiting: &coreV1.ContainerStateWaiting{}}},
			},
		},
	}

	pvcs, err := filterAvailablePvcInPod(pod)
	if err != nil {
		t.Fatalf("unexpected error for non-running container without PVCs: %v", err)
	}
	if !reflect.DeepEqual(pvcs, []string{"my-pvc"}) {
		t.Fatalf("expected [my-pvc], got %+v", pvcs)
	}
}
