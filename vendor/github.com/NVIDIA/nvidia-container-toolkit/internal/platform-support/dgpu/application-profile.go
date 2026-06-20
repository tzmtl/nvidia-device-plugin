/**
# Copyright 2026 NVIDIA CORPORATION
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#     http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.
**/

package dgpu

import (
	"fmt"
	"strconv"

	"github.com/NVIDIA/nvidia-container-toolkit/internal/discover"
)

type gpuMinorNumber interface {
	GetMinorNumber() (int, error)
}

func (o *options) newNvidiaApplicationProfileHookDiscoverer(id gpuMinorNumber) (discover.Discover, error) {
	if o.hookCreator == nil || id == nil {
		return nil, nil
	}

	minor, err := id.GetMinorNumber()
	if err != nil {
		return nil, fmt.Errorf("error getting GPU minor number: %w", err)
	}

	return discover.NewNvidiaApplicationProfileHookDiscoverer(o.hookCreator, strconv.Itoa(minor)), nil
}
