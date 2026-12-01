/*
 * Copyright 2026 InfAI (CC SES)
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *    http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

package pkg

import (
	"context"

	devicerepo "github.com/SENERGY-Platform/device-repository/v3/lib/client"
	"github.com/SENERGY-Platform/device-repository/v3/lib/model"
	"github.com/SENERGY-Platform/models/go/models"
)

// contextFree gives the device-repository client, whose methods take a context
// since v3.15, the context-free methods that the ontology and devices packages
// call. The calls run with context.Background(), as they did before the client
// took a context.
type contextFree struct {
	client devicerepo.Interface
}

func (this contextFree) GetAspectNodes() ([]models.AspectNode, error, int) {
	return this.client.GetAspectNodes(context.Background())
}

func (this contextFree) GetFunctionsByType(rdfType string) ([]models.Function, error, int) {
	return this.client.GetFunctionsByType(context.Background(), rdfType)
}

func (this contextFree) ListCharacteristics(options model.CharacteristicListOptions) ([]models.Characteristic, int64, error, int) {
	return this.client.ListCharacteristics(context.Background(), options)
}

func (this contextFree) ListConceptsWithCharacteristics(options model.ConceptListOptions) ([]models.ConceptWithCharacteristics, int64, error, int) {
	return this.client.ListConceptsWithCharacteristics(context.Background(), options)
}

func (this contextFree) GetDeviceClasses() ([]models.DeviceClass, error, int) {
	return this.client.GetDeviceClasses(context.Background())
}

func (this contextFree) ListAspectClasses(options model.AspectClassListOptions) ([]models.AspectClass, int64, error, int) {
	return this.client.ListAspectClasses(context.Background(), options)
}

func (this contextFree) GetLastUpdateTimestamps(token string, userId string) ([]model.LastUpdateTimestamp, error, int) {
	return this.client.GetLastUpdateTimestamps(context.Background(), token, userId)
}

func (this contextFree) GetDeviceTypeSelectablesV2(query []model.FilterCriteria, pathPrefix string, includeModified bool, servicesMustMatchAllCriteria bool) ([]model.DeviceTypeSelectable, error, int) {
	return this.client.GetDeviceTypeSelectablesV2(context.Background(), query, pathPrefix, includeModified, servicesMustMatchAllCriteria)
}

func (this contextFree) ListDeviceGroups(token string, options model.DeviceGroupListOptions) ([]models.DeviceGroup, int64, error, int) {
	return this.client.ListDeviceGroups(context.Background(), token, options)
}

func (this contextFree) ListGraphs(token string, options model.GraphListOptions) ([]models.Graph, int64, error, int) {
	return this.client.ListGraphs(context.Background(), token, options)
}

func (this contextFree) ListExtendedDevices(token string, options model.ExtendedDeviceListOptions) ([]models.ExtendedDevice, int64, error, int) {
	return this.client.ListExtendedDevices(context.Background(), token, options)
}

func (this contextFree) ReadExtendedDevice(id string, token string, action model.AuthAction, fullDt bool) (models.ExtendedDevice, error, int) {
	return this.client.ReadExtendedDevice(context.Background(), id, token, action, fullDt)
}

func (this contextFree) ListDeviceTypesV3(token string, options model.DeviceTypeListOptions) ([]models.DeviceType, int64, error, int) {
	return this.client.ListDeviceTypesV3(context.Background(), token, options)
}
