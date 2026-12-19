////////////////////////////////////////////////////////////////////////////////
//                                                                            //
//  Copyright 2026 SONiC contributors.                                       //
//                                                                            //
//  Licensed under the Apache License, Version 2.0 (the "License");           //
//  you may not use this file except in compliance with the License.          //
//  You may obtain a copy of the License at                                   //
//                                                                            //
//     http://www.apache.org/licenses/LICENSE-2.0                             //
//                                                                            //
//  Unless required by applicable law or agreed to in writing, software       //
//  distributed under the License is distributed on an "AS IS" BASIS,         //
//  WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.  //
//  See the License for the specific language governing permissions and       //
//  limitations under the License.                                            //
//                                                                            //
////////////////////////////////////////////////////////////////////////////////

package translib

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"github.com/Azure/sonic-mgmt-common/translib/db"
	"github.com/Azure/sonic-mgmt-common/translib/internal/apis"
	"github.com/Azure/sonic-mgmt-common/translib/ocbinds"
	"github.com/Azure/sonic-mgmt-common/translib/path"
	"github.com/Azure/sonic-mgmt-common/translib/tlerr"
	log "github.com/golang/glog"
	"github.com/openconfig/gnmi/proto/gnmi"
	"github.com/openconfig/ygot/util"
	"github.com/openconfig/ygot/ygot"
)

const (
	platformFaultPath         = "/openconfig-platform:components/component/healthz/faults"
	platformFaultModule       = "openconfig-platform-healthz-fault"
	platformFaultModulePrefix = "oc-platform-healthz-fault"
)

var platformFaultTableSpec = db.TableSpec{Name: "FAULT_INFO", CompCt: 2}

type platformFault struct {
	component         string
	symptomName       string
	symptom           ocbinds.E_OpenconfigPlatformHealthzFault_SYMPTOM_BASE
	status            ocbinds.E_OpenconfigPlatform_Components_Component_Healthz_Faults_Fault_State_Status
	originTime        uint64
	lastDetectionTime uint64
	occurrences       uint64
	description       string
	repairActions     []ocbinds.E_OpenconfigPlatformHealthzFault_ACTION_BASE
}

type platformFaultRow struct {
	key   db.Key
	entry db.Value
}

type faultRepairAction struct {
	Action string `json:"action"`
}

// normalizePlatformSchemaPath compares validated descendants by local name,
// retaining the root module used for app dispatch. Schema paths have no keys.
func normalizePlatformSchemaPath(schemaPath string) string {
	elems := strings.Split(schemaPath, "/")
	for i := 2; i < len(elems); i++ {
		elems[i] = util.StripModulePrefix(elems[i])
	}
	return strings.Join(elems, "/")
}

func platformPathNeedsFaults(targetPath string) bool {
	targetPath = normalizePlatformSchemaPath(targetPath)
	return strings.HasPrefix(targetPath, platformFaultPath) ||
		strings.HasPrefix(platformFaultPath, targetPath)
}

func platformPathNeedsEeprom(targetPath, componentName string) bool {
	switch targetPath {
	case "/openconfig-platform:components":
		return true
	case "/openconfig-platform:components/component":
		return componentName == "" || componentName == "System Eeprom"
	default:
		return strings.HasPrefix(targetPath, "/openconfig-platform:components/component/state")
	}
}

func (app *PlatformApp) doGetFaults(stateDb *db.DB) (int, error) {
	component := app.path.StringVar("name", "*")
	symptom, err := platformFaultIdentityName(app.path.StringVar("symptom", "*"))
	if err != nil {
		return 0, fmt.Errorf("invalid symptom filter: %w", err)
	}
	var remediationIndex *uint64
	if index := app.path.Var("index"); index != "" && index != "*" {
		value, err := strconv.ParseUint(index, 10, 64)
		if err != nil {
			return 0, tlerr.InvalidArgs("invalid remediation index: %v", err)
		}
		remediationIndex = &value
	}

	var keys []db.Key
	if component == "*" || symptom == "*" {
		// Discover keys once and filter the decoded identities before reading rows.
		keys, err = platformHealthzKeys(stateDb, &platformFaultTableSpec, db.Key{Comp: []string{faultKeyPattern(component), "*"}})
	} else if !stateDb.IsOpen() {
		err = tlerr.TranslibDBConnectionReset{}
	} else {
		keys = platformFaultKeys(component, symptom)
	}
	if err != nil {
		return 0, fmt.Errorf("FAULT_INFO keys get failed: %w", err)
	}

	rows := make([]platformFaultRow, 0, len(keys))
	for _, key := range keys {
		if symptom != "*" && component == "*" {
			decoded, err := decodeFaultKeyComponent(key.Get(1))
			identity, identityErr := platformFaultIdentityName(decoded)
			if err != nil || identityErr != nil || identity != symptom {
				continue
			}
		}
		entry, err := stateDb.GetEntry(&platformFaultTableSpec, key)
		if err != nil {
			if !tlerr.IsTranslibRedisClientEntryNotExist(err) {
				log.Warningf("Skipping FAULT_INFO key %v: %v", key.Comp, err)
			}
			continue
		}
		rows = append(rows, platformFaultRow{key: key, entry: entry})
	}
	return addPlatformFaultRows(
		app.getAppRootObject(), rows, component, symptom, remediationIndex,
	), nil
}

func addPlatformFaultRows(components *ocbinds.OpenconfigPlatform_Components, rows []platformFaultRow, componentFilter, symptomFilter string, remediationIndex *uint64) int {
	added := 0
	for _, row := range rows {
		fault, err := parsePlatformFault(row.key, row.entry)
		if err != nil {
			log.Warningf("Skipping malformed FAULT_INFO key %v: %v", row.key.Comp, err)
			continue
		}
		if componentFilter != "" && componentFilter != "*" && componentFilter != fault.component {
			continue
		}
		if symptomFilter != "" && symptomFilter != "*" && symptomFilter != fault.symptomName {
			continue
		}
		if err := addPlatformFault(components, fault, remediationIndex); err != nil {
			log.Warningf("Skipping FAULT_INFO key %v: %v", row.key.Comp, err)
			continue
		}
		added++
	}
	return added
}

func parsePlatformFault(key db.Key, entry db.Value) (*platformFault, error) {
	if key.Len() != 2 {
		return nil, fmt.Errorf("expected two key components, got %d", key.Len())
	}

	if strings.TrimSpace(entry.Get("component_type")) == "" {
		return nil, errors.New("component_type is empty")
	}
	componentName := strings.TrimSpace(entry.Get("component_name"))
	if componentName == "" {
		return nil, errors.New("component_name is empty")
	}

	symptomName, err := platformFaultIdentityName(entry.Get("symptom"))
	if err != nil {
		return nil, err
	}
	keyComponent, err := decodeFaultKeyComponent(key.Get(0))
	if err != nil {
		return nil, fmt.Errorf("invalid component key: %w", err)
	}
	keySymptom, err := decodeFaultKeyComponent(key.Get(1))
	if err != nil {
		return nil, fmt.Errorf("invalid symptom key: %w", err)
	}
	keySymptomName, err := platformFaultIdentityName(keySymptom)
	if err != nil {
		return nil, fmt.Errorf("invalid symptom key: %w", err)
	}
	if keyComponent != componentName || keySymptomName != symptomName {
		return nil, errors.New("key does not match component_name and symptom")
	}

	symptom, err := platformFaultSymptom(symptomName)
	if err != nil {
		return nil, err
	}
	status, err := platformFaultStatus(strings.TrimSpace(entry.Get("status")))
	if err != nil {
		return nil, err
	}
	originTime, err := decimalEpochToNanoseconds(entry.Get("origin_time"))
	if err != nil {
		return nil, fmt.Errorf("invalid origin_time: %w", err)
	}
	lastDetectionTime, err := decimalEpochToNanoseconds(entry.Get("last_detection_time"))
	if err != nil {
		return nil, fmt.Errorf("invalid last_detection_time: %w", err)
	}
	occurrences, err := strconv.ParseUint(entry.Get("occurrences"), 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid occurrences: %w", err)
	}
	if occurrences == 0 {
		return nil, errors.New("occurrences must be at least 1")
	}

	actions, err := parsePlatformRepairActions(entry.Get("repair_actions"))
	if err != nil {
		return nil, err
	}
	if status == ocbinds.OpenconfigPlatform_Components_Component_Healthz_Faults_Fault_State_Status_ACTIVE && len(actions) == 0 {
		return nil, errors.New("active fault has no repair_actions")
	}
	description := entry.Get("description")
	if strings.TrimSpace(description) == "" {
		return nil, errors.New("description is empty")
	}

	return &platformFault{
		component:         componentName,
		symptomName:       symptomName,
		symptom:           symptom,
		status:            status,
		originTime:        originTime,
		lastDetectionTime: lastDetectionTime,
		occurrences:       occurrences,
		description:       description,
		repairActions:     actions,
	}, nil
}

func encodeFaultKeyComponent(value string) string {
	// DLDD uses Python's quote(value, safe=""), which preserves only RFC 3986
	// unreserved bytes. net/url.PathEscape preserves additional path bytes and
	// therefore cannot be used to construct a matching Redis key.
	const hexadecimal = "0123456789ABCDEF"
	var encoded strings.Builder
	for i := 0; i < len(value); i++ {
		character := value[i]
		if (character >= 'a' && character <= 'z') ||
			(character >= 'A' && character <= 'Z') ||
			(character >= '0' && character <= '9') ||
			character == '-' || character == '.' || character == '_' || character == '~' {
			encoded.WriteByte(character)
			continue
		}
		encoded.WriteByte('%')
		encoded.WriteByte(hexadecimal[character>>4])
		encoded.WriteByte(hexadecimal[character&0x0f])
	}
	return encoded.String()
}

func faultKeyPattern(value string) string {
	if value == "*" {
		return value
	}
	return encodeFaultKeyComponent(value)
}

func platformFaultKeys(component, symptom string) []db.Key {
	component = faultKeyPattern(component)
	if symptom == "*" {
		return []db.Key{{Comp: []string{component, "*"}}}
	}
	// Prefer the canonical row if more than one spelling exists.
	return []db.Key{
		{Comp: []string{component, encodeFaultKeyComponent(platformFaultModulePrefix + ":" + symptom)}},
		{Comp: []string{component, encodeFaultKeyComponent(platformFaultModule + ":" + symptom)}},
		{Comp: []string{component, encodeFaultKeyComponent(symptom)}},
	}
}

func decodeFaultKeyComponent(value string) (string, error) {
	return url.PathUnescape(value)
}

func parsePlatformRepairActions(value string) ([]ocbinds.E_OpenconfigPlatformHealthzFault_ACTION_BASE, error) {
	if strings.TrimSpace(value) == "" {
		return nil, errors.New("repair_actions is missing")
	}

	var raw []faultRepairAction
	if err := json.Unmarshal([]byte(value), &raw); err != nil {
		return nil, fmt.Errorf("invalid repair_actions: %w", err)
	}
	if raw == nil {
		return nil, errors.New("repair_actions must be an array")
	}

	actions := make([]ocbinds.E_OpenconfigPlatformHealthzFault_ACTION_BASE, 0, len(raw))
	for i, item := range raw {
		action, err := platformFaultAction(item.Action)
		if err != nil {
			return nil, fmt.Errorf("invalid repair_actions[%d]: %w", i, err)
		}
		actions = append(actions, action)
	}
	return actions, nil
}

func addPlatformFault(components *ocbinds.OpenconfigPlatform_Components, fault *platformFault, remediationIndex *uint64) error {
	component := components.Component[fault.component]
	if component == nil {
		var err error
		component, err = components.NewComponent(fault.component)
		if err != nil {
			return err
		}
	}
	if component.Healthz == nil {
		component.Healthz = &ocbinds.OpenconfigPlatform_Components_Component_Healthz{}
	}
	if component.Healthz.Faults == nil {
		component.Healthz.Faults = &ocbinds.OpenconfigPlatform_Components_Component_Healthz_Faults{}
	}

	// GET request binding can already have created this keyed list entry.
	faultNode := component.Healthz.Faults.Fault[fault.symptom]
	if faultNode == nil {
		var err error
		faultNode, err = component.Healthz.Faults.NewFault(fault.symptom)
		if err != nil {
			return err
		}
	}
	faultNode.State = &ocbinds.OpenconfigPlatform_Components_Component_Healthz_Faults_Fault_State{
		Counters: &ocbinds.OpenconfigPlatform_Components_Component_Healthz_Faults_Fault_State_Counters{
			Occurrences: &fault.occurrences,
		},
		LastDetectionTime: &fault.lastDetectionTime,
		OriginTime:        &fault.originTime,
		Status:            fault.status,
		Symptom:           fault.symptom,
	}
	if fault.description != "" {
		faultNode.State.Description = &fault.description
	}

	faultNode.Remediations = nil
	if len(fault.repairActions) == 0 {
		return nil
	}
	faultNode.Remediations = &ocbinds.OpenconfigPlatform_Components_Component_Healthz_Faults_Fault_Remediations{}
	for i, action := range fault.repairActions {
		index := uint64(i)
		if remediationIndex != nil && index != *remediationIndex {
			continue
		}
		remediation, err := faultNode.Remediations.NewRemediation(index)
		if err != nil {
			return err
		}
		remediation.State = &ocbinds.OpenconfigPlatform_Components_Component_Healthz_Faults_Fault_Remediations_Remediation_State{
			Action: action,
			Index:  &index,
			Target: &fault.component,
		}
	}
	return nil
}

func decimalEpochToNanoseconds(value string) (uint64, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, errors.New("empty timestamp")
	}
	if strings.HasPrefix(value, "+") || strings.HasPrefix(value, "-") {
		return 0, errors.New("timestamp must be non-negative decimal seconds")
	}

	parts := strings.Split(value, ".")
	if len(parts) > 2 || parts[0] == "" {
		return 0, errors.New("timestamp must be decimal seconds")
	}
	seconds, err := strconv.ParseUint(parts[0], 10, 64)
	if err != nil {
		return 0, err
	}
	if seconds > math.MaxUint64/1_000_000_000 {
		return 0, errors.New("timestamp overflows nanoseconds")
	}

	var fraction uint64
	if len(parts) == 2 {
		if parts[1] == "" {
			return 0, errors.New("timestamp fraction is empty")
		}
		fractionText := strings.TrimRight(parts[1], "0")
		if fractionText == "" {
			fractionText = "0"
		}
		if len(fractionText) > 9 {
			return 0, errors.New("timestamp has sub-nanosecond precision")
		}
		for _, digit := range fractionText {
			if digit < '0' || digit > '9' {
				return 0, errors.New("timestamp must be decimal seconds")
			}
		}
		fraction, err = strconv.ParseUint(fractionText, 10, 64)
		if err != nil {
			return 0, err
		}
		for i := len(fractionText); i < 9; i++ {
			fraction *= 10
		}
	}

	nanoseconds := seconds * 1_000_000_000
	if nanoseconds > math.MaxUint64-fraction {
		return 0, errors.New("timestamp overflows nanoseconds")
	}
	return nanoseconds + fraction, nil
}

func parsePlatformFaultIdentity(value string, allowFilterValue bool) (string, string, error) {
	value = strings.TrimSpace(value)
	if allowFilterValue && (value == "" || value == "*") {
		return "", value, nil
	}

	parts := strings.Split(value, ":")
	if len(parts) > 2 {
		return "", "", fmt.Errorf("invalid identity %q", value)
	}
	module, identity := platformFaultModule, parts[0]
	if len(parts) == 2 {
		module, identity = parts[0], parts[1]
	}
	if module == platformFaultModulePrefix {
		module = platformFaultModule
	}
	if module == "" || identity == "" {
		return "", "", fmt.Errorf("invalid identity %q", value)
	}
	return module, identity, nil
}

func platformFaultIdentityName(value string) (string, error) {
	module, identity, err := parsePlatformFaultIdentity(value, true)
	if err != nil {
		return "", err
	}
	if module != "" && module != platformFaultModule {
		return "", fmt.Errorf("unsupported identity namespace %q", module)
	}
	return identity, nil
}

func platformFaultSymptom(value string) (ocbinds.E_OpenconfigPlatformHealthzFault_SYMPTOM_BASE, error) {
	const enumName = "E_OpenconfigPlatformHealthzFault_SYMPTOM_BASE"
	identities, ok := ocbinds.OpenconfigPlatformHealthzFault_SYMPTOM_BASE_UNSET.ΛMap()[enumName]
	if !ok {
		return ocbinds.OpenconfigPlatformHealthzFault_SYMPTOM_BASE_UNSET,
			fmt.Errorf("generated identity map %q is unavailable", enumName)
	}
	identityValue, err := platformFaultIdentityValue(value, identities)
	if err != nil {
		return ocbinds.OpenconfigPlatformHealthzFault_SYMPTOM_BASE_UNSET, err
	}
	return ocbinds.E_OpenconfigPlatformHealthzFault_SYMPTOM_BASE(identityValue), nil
}

func platformFaultAction(value string) (ocbinds.E_OpenconfigPlatformHealthzFault_ACTION_BASE, error) {
	const enumName = "E_OpenconfigPlatformHealthzFault_ACTION_BASE"
	identities, ok := ocbinds.OpenconfigPlatformHealthzFault_ACTION_BASE_UNSET.ΛMap()[enumName]
	if !ok {
		return ocbinds.OpenconfigPlatformHealthzFault_ACTION_BASE_UNSET,
			fmt.Errorf("generated identity map %q is unavailable", enumName)
	}
	identityValue, err := platformFaultIdentityValue(value, identities)
	if err != nil {
		return ocbinds.OpenconfigPlatformHealthzFault_ACTION_BASE_UNSET, err
	}
	return ocbinds.E_OpenconfigPlatformHealthzFault_ACTION_BASE(identityValue), nil
}

func platformFaultIdentityValue(value string, identities map[int64]ygot.EnumDefinition) (int64, error) {
	module, identity, err := parsePlatformFaultIdentity(value, false)
	if err != nil {
		return 0, err
	}
	for enumValue, definition := range identities {
		if definition.Name == identity && definition.DefiningModule == module {
			return enumValue, nil
		}
	}
	return 0, fmt.Errorf("unsupported identity %q", value)
}

func platformFaultStatus(value string) (ocbinds.E_OpenconfigPlatform_Components_Component_Healthz_Faults_Fault_State_Status, error) {
	switch value {
	case "UNSPECIFIED":
		return ocbinds.OpenconfigPlatform_Components_Component_Healthz_Faults_Fault_State_Status_UNSPECIFIED, nil
	case "ACTIVE":
		return ocbinds.OpenconfigPlatform_Components_Component_Healthz_Faults_Fault_State_Status_ACTIVE, nil
	case "INACTIVE":
		return ocbinds.OpenconfigPlatform_Components_Component_Healthz_Faults_Fault_State_Status_INACTIVE, nil
	default:
		return ocbinds.OpenconfigPlatform_Components_Component_Healthz_Faults_Fault_State_Status_UNSET,
			fmt.Errorf("unsupported status %q", value)
	}
}

func (app *PlatformApp) translateFaultSubscribe(req translateSubRequest) (translateSubResponse, error) {
	targetPath, err := getYangPathFromUri(req.path)
	if err != nil || !platformPathNeedsFaults(targetPath) {
		return emptySubscribeResponse(req.path)
	}

	pathInfo := NewPathInfo(req.path)
	component := pathInfo.StringVar("name", "*")
	symptom, err := platformFaultIdentityName(pathInfo.StringVar("symptom", "*"))
	if err != nil {
		return translateSubResponse{}, tlerr.InvalidArgs("invalid symptom: %v", err)
	}
	subscribePath, err := ygot.StringToStructuredPath(req.path)
	if err != nil {
		return translateSubResponse{}, err
	}

	var faultResponse translateSubResponse
	for _, key := range platformFaultKeys(component, symptom) {
		faultResponse.ntfAppInfoTrgt = append(faultResponse.ntfAppInfoTrgt, &notificationAppInfo{
			dbno:                db.StateDB,
			table:               &platformFaultTableSpec,
			key:                 &key,
			path:                subscribePath,
			handlerFunc:         processPlatformFaultOnChange,
			isOnChangeSupported: true,
			pType:               OnChange,
		})
	}
	if normalizePlatformSchemaPath(targetPath) == platformHealthzPath || strings.HasPrefix(
		normalizePlatformSchemaPath(targetPath), platformFaultPath,
	) {
		return faultResponse, nil
	}

	response, err := emptySubscribeResponse(req.path)
	if err != nil {
		return translateSubResponse{}, err
	}
	response.ntfAppInfoTrgtChlds = faultResponse.ntfAppInfoTrgt
	return response, nil
}

func (app *PlatformApp) processFaultSubscribe(req processSubRequest) (processSubResponse, error) {
	if req.table == nil || req.table.Name != platformFaultTableSpec.Name ||
		req.key == nil || req.key.Len() != platformFaultTableSpec.CompCt {
		return processSubResponse{}, tlerr.New("unsupported platform subscription")
	}
	resolved := path.Clone(req.path)
	component, err := decodeFaultKeyComponent(req.key.Get(0))
	if err != nil {
		return processSubResponse{}, err
	}
	symptom, err := decodeFaultKeyComponent(req.key.Get(1))
	if err != nil {
		return processSubResponse{}, err
	}
	symptom, err = platformFaultIdentityName(symptom)
	if err != nil {
		return processSubResponse{}, err
	}
	resolvePlatformFaultPath(resolved, component, symptom)
	return processSubResponse{path: resolved}, nil
}

func processPlatformFaultOnChange(ctx *apis.NotificationContext, sender apis.NotificationSender) {
	if ctx == nil || ctx.Key == nil || ctx.Key.Len() != 2 {
		return
	}

	oldFault, oldErr := parsePlatformFault(*ctx.Key, ctx.OldValue)
	newFault, newErr := parsePlatformFault(*ctx.Key, ctx.NewValue)
	if oldErr != nil && newErr != nil {
		return
	}

	var component, symptom string
	if newErr == nil {
		component = newFault.component
		symptom = newFault.symptomName
	} else if oldErr == nil {
		component = oldFault.component
		symptom = oldFault.symptomName
	}

	notify := func(subscribePath *gnmi.Path, exists bool) (string, string) {
		target := platformFaultNotificationPath(subscribePath, component, symptom)
		if target == "" {
			return "", ""
		}
		parent, relative := path.SplitLastElem(target)
		// Scalar updates qualify the prefix and leave child names unqualified.
		wireRelative := "/" + util.StripModulePrefix(strings.TrimPrefix(relative, "/"))
		if exists {
			sender.Send(&apis.Notification{Path: parent, UpdatePaths: []string{relative}})
		} else {
			sender.Send(&apis.Notification{Path: parent, Delete: []string{wireRelative}})
		}
		return parent, wireRelative
	}
	oldCount, newCount := 0, 0
	if oldErr == nil {
		oldCount = len(oldFault.repairActions)
	}
	if newErr == nil {
		newCount = len(newFault.repairActions)
	}
	for i, elem := range ctx.Path.GetElem() {
		if util.StripModulePrefix(elem.Name) != "remediation" {
			continue
		}
		leaf := util.StripModulePrefix(ctx.Path.Elem[len(ctx.Path.Elem)-1].Name)
		count := max(oldCount, newCount)
		changed := func(index int) bool {
			if index >= oldCount || index >= newCount {
				return true
			}
			return leaf != "index" && leaf != "target" && oldFault.repairActions[index] != newFault.repairActions[index]
		}
		if value := elem.Key["index"]; value != "" && value != "*" {
			index, err := strconv.ParseUint(value, 10, 64)
			if err == nil && index < uint64(count) && changed(int(index)) {
				notify(ctx.Path, index < uint64(newCount))
			}
			return
		}
		for index := 0; index < count; index++ {
			if !changed(index) {
				continue
			}
			resolved := path.Clone(ctx.Path)
			path.SetKeyAt(resolved, i, "index", strconv.Itoa(index))
			notify(resolved, index < newCount)
		}
		return
	}
	if oldErr == nil && newErr == nil && !platformFaultSubscribedValueChanged(ctx.Path, oldFault, newFault) {
		return
	}
	prefix, relative := notify(ctx.Path, newErr == nil)
	if relative != "" && newErr == nil && newCount < oldCount {
		schemaPath, err := getYangPathFromUri(path.String(ctx.Path))
		schemaPath = normalizePlatformSchemaPath(schemaPath)
		remediations := platformFaultPath + "/fault/remediations"
		if err != nil || !strings.HasPrefix(remediations, schemaPath) {
			return
		}

		parent := prefix + relative
		if schemaPath != remediations {
			parent += "/remediations"
		}
		deleted := make([]string, 0, oldCount-newCount)
		for index := newCount; index < oldCount; index++ {
			deleted = append(deleted, "/remediation[index="+strconv.Itoa(index)+"]")
		}
		sender.Send(&apis.Notification{Path: parent, Delete: deleted})
	}
}

func platformFaultSubscribedValueChanged(subscribePath *gnmi.Path, oldFault, newFault *platformFault) bool {
	statusChanged := oldFault.status != newFault.status
	originChanged := oldFault.originTime != newFault.originTime
	detectionChanged := oldFault.lastDetectionTime != newFault.lastDetectionTime
	occurrencesChanged := oldFault.occurrences != newFault.occurrences
	descriptionChanged := oldFault.description != newFault.description
	stateChanged := statusChanged || originChanged || detectionChanged || occurrencesChanged || descriptionChanged
	leaf := ""
	if elems := subscribePath.GetElem(); len(elems) != 0 {
		leaf = util.StripModulePrefix(elems[len(elems)-1].Name)
	}
	switch leaf {
	case "status":
		return statusChanged
	case "origin-time":
		return originChanged
	case "last-detection-time":
		return detectionChanged
	case "counters", "occurrences":
		return occurrencesChanged
	case "description":
		return descriptionChanged
	case "symptom":
		return false // The valid rows have the same Redis key.
	case "state":
		return stateChanged
	case "remediations":
		return !slices.Equal(oldFault.repairActions, newFault.repairActions)
	default:
		return stateChanged || !slices.Equal(oldFault.repairActions, newFault.repairActions)
	}
}

func platformFaultNotificationPath(subscribePath *gnmi.Path, component, symptom string) string {
	resolved := path.Clone(subscribePath)
	resolvePlatformFaultPath(resolved, component, symptom)

	if path.Len(resolved) < 5 {
		resolved = &gnmi.Path{Elem: []*gnmi.PathElem{
			{Name: "openconfig-platform:components"},
			{Name: "component", Key: map[string]string{"name": component}},
			{Name: "healthz"},
			{Name: "faults"},
			{Name: "fault", Key: map[string]string{"symptom": symptom}},
		}}
	}
	result, err := ygot.PathToString(resolved)
	if err != nil {
		return ""
	}
	return result
}

func resolvePlatformFaultPath(p *gnmi.Path, component, symptom string) {
	for i, elem := range p.Elem {
		switch util.StripModulePrefix(elem.Name) {
		case "component":
			path.SetKeyAt(p, i, "name", component)
		case "fault":
			path.SetKeyAt(p, i, "symptom", symptom)
		}
	}
}
