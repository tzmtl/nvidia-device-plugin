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

package discover

// applicationProfileHookDiscoverer discovers the hook required to write the
// NVIDIA application profile for selected GPU minors.
type applicationProfileHookDiscoverer struct {
	gpuMinors   []string
	hookCreator HookCreator
}

var _ Discover = (*applicationProfileHookDiscoverer)(nil)

// NewNvidiaApplicationProfileHookDiscoverer creates a discoverer that injects a
// hook to write /etc/nvidia/nvidia-application-profiles-rc.d/10-container.conf.
func NewNvidiaApplicationProfileHookDiscoverer(hookCreator HookCreator, gpuMinors ...string) Discover {
	if hookCreator == nil {
		return nil
	}

	seen := make(map[string]bool)
	var filtered []string
	for _, minor := range gpuMinors {
		if minor == "" || seen[minor] {
			continue
		}
		seen[minor] = true
		filtered = append(filtered, minor)
	}
	if len(filtered) == 0 {
		return nil
	}

	return &applicationProfileHookDiscoverer{
		gpuMinors:   filtered,
		hookCreator: hookCreator,
	}
}

// Devices returns an empty list of devices for the application profile hook discoverer.
func (d *applicationProfileHookDiscoverer) Devices() ([]Device, error) {
	return nil, nil
}

// EnvVars returns an empty list of environment variables for the application profile hook discoverer.
func (d *applicationProfileHookDiscoverer) EnvVars() ([]EnvVar, error) {
	return nil, nil
}

// Mounts returns an empty list of mounts for the application profile hook discoverer.
func (d *applicationProfileHookDiscoverer) Mounts() ([]Mount, error) {
	return nil, nil
}

// Hooks returns the hook that writes the NVIDIA application profile.
func (d *applicationProfileHookDiscoverer) Hooks() ([]Hook, error) {
	hook := d.hookCreator.Create(UpdateNvidiaApplicationProfileHook, d.gpuMinors...)
	return hook.Hooks()
}
