//////////////////////////////////////////////////////////////////////////
//
// Copyright 2024 Dell, Inc.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
//
//////////////////////////////////////////////////////////////////////////

package transformer

import (
	"errors"
	"fmt"
	"net"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"inet.af/netaddr"

	"github.com/Azure/sonic-mgmt-common/translib/db"
	"github.com/Azure/sonic-mgmt-common/translib/ocbinds"
	"github.com/Azure/sonic-mgmt-common/translib/platform"
	"github.com/Azure/sonic-mgmt-common/translib/tlerr"
	log "github.com/golang/glog"
	"github.com/openconfig/ygot/ygot"
)

func init() {
	XlateFuncBind("intf_table_xfmr", intf_table_xfmr)
	XlateFuncBind("YangToDb_intf_tbl_key_xfmr", YangToDb_intf_tbl_key_xfmr)
	XlateFuncBind("DbToYang_intf_tbl_key_xfmr", DbToYang_intf_tbl_key_xfmr)
	XlateFuncBind("YangToDb_intf_name_xfmr", YangToDb_intf_name_xfmr)
	XlateFuncBind("DbToYang_intf_name_xfmr", DbToYang_intf_name_xfmr)
	XlateFuncBind("YangToDb_intf_mtu_xfmr", YangToDb_intf_mtu_xfmr)
	XlateFuncBind("DbToYang_intf_mtu_xfmr", DbToYang_intf_mtu_xfmr)
	XlateFuncBind("DbToYang_intf_admin_status_xfmr", DbToYang_intf_admin_status_xfmr)
	XlateFuncBind("YangToDb_intf_enabled_xfmr", YangToDb_intf_enabled_xfmr)
	XlateFuncBind("DbToYang_intf_enabled_xfmr", DbToYang_intf_enabled_xfmr)
	XlateFuncBind("DbToYang_intf_eth_aggr_id_xfmr", DbToYang_intf_eth_aggr_id_xfmr)
	XlateFuncBind("YangToDb_intf_eth_port_config_xfmr", YangToDb_intf_eth_port_config_xfmr)
	XlateFuncBind("DbToYang_intf_eth_port_config_xfmr", DbToYang_intf_eth_port_config_xfmr)
	XlateFuncBind("Subscribe_intf_eth_port_config_xfmr", Subscribe_intf_eth_port_config_xfmr)
	XlateFuncBind("DbToYangPath_intf_eth_port_config_path_xfmr", DbToYangPath_intf_eth_port_config_path_xfmr)
	XlateFuncBind("DbToYang_intf_eth_auto_neg_xfmr", DbToYang_intf_eth_auto_neg_xfmr)
	XlateFuncBind("DbToYang_intf_eth_port_speed_xfmr", DbToYang_intf_eth_port_speed_xfmr)
	XlateFuncBind("DbToYang_intf_hardware_port_xfmr", DbToYang_intf_hardware_port_xfmr)
	XlateFuncBind("DbToYang_intf_transceiver_xfmr", DbToYang_intf_transceiver_xfmr)
	XlateFuncBind("DbToYang_intf_physical_channel_xfmr", DbToYang_intf_physical_channel_xfmr)
	XlateFuncBind("DbToYangPath_intf_path_xfmr", DbToYangPath_intf_path_xfmr)
	XlateFuncBind("YangToDb_pins_if_id_xfmr", YangToDb_pins_if_id_xfmr)
	XlateFuncBind("DbToYang_pins_if_id_xfmr", DbToYang_pins_if_id_xfmr)

	XlateFuncBind("DbToYang_intf_get_counters_xfmr", DbToYang_intf_get_counters_xfmr)
	XlateFuncBind("DbToYang_intf_get_ether_counters_xfmr", DbToYang_intf_get_ether_counters_xfmr)
	XlateFuncBind("Subscribe_intf_get_counters_xfmr", Subscribe_intf_get_counters_xfmr)
	XlateFuncBind("DbToYangPath_intf_get_counters_path_xfmr", DbToYangPath_intf_get_counters_path_xfmr)
	XlateFuncBind("Subscribe_intf_get_ether_counters_xfmr", Subscribe_intf_get_ether_counters_xfmr)

	XlateFuncBind("YangToDb_intf_subintfs_xfmr", YangToDb_intf_subintfs_xfmr)
	XlateFuncBind("DbToYang_intf_subintfs_xfmr", DbToYang_intf_subintfs_xfmr)

	XlateFuncBind("YangToDb_subintf_ip_addr_key_xfmr", YangToDb_subintf_ip_addr_key_xfmr)
	XlateFuncBind("DbToYang_subintf_ip_addr_key_xfmr", DbToYang_subintf_ip_addr_key_xfmr)
	XlateFuncBind("YangToDb_intf_ip_addr_xfmr", YangToDb_intf_ip_addr_xfmr)
	XlateFuncBind("DbToYang_intf_ip_addr_xfmr", DbToYang_intf_ip_addr_xfmr)

	XlateFuncBind("intf_subintfs_table_xfmr", intf_subintfs_table_xfmr)
	XlateFuncBind("YangToDb_subif_index_xfmr", YangToDb_subif_index_xfmr)
	XlateFuncBind("DbToYang_subif_index_xfmr", DbToYang_subif_index_xfmr)
	XlateFuncBind("DbToYangPath_intf_ip_path_xfmr", DbToYangPath_intf_ip_path_xfmr)
	XlateFuncBind("Subscribe_intf_ip_addr_xfmr", Subscribe_intf_ip_addr_xfmr)
	XlateFuncBind("Subscribe_routed_vlan_ip_addr_xfmr", Subscribe_routed_vlan_ip_addr_xfmr)

	XlateFuncBind("YangToDb_subintf_ipv6_tbl_key_xfmr", YangToDb_subintf_ipv6_tbl_key_xfmr)
	XlateFuncBind("DbToYang_subintf_ipv6_tbl_key_xfmr", DbToYang_subintf_ipv6_tbl_key_xfmr)
	XlateFuncBind("YangToDb_ipv6_enabled_xfmr", YangToDb_ipv6_enabled_xfmr)
	XlateFuncBind("DbToYang_ipv6_enabled_xfmr", DbToYang_ipv6_enabled_xfmr)

	XlateFuncBind("intf_post_xfmr", intf_post_xfmr)
	XlateFuncBind("intf_pre_xfmr", intf_pre_xfmr)

	XlateFuncBind("DbToYang_intf_routed_vlan_name_xfmr", DbToYang_intf_routed_vlan_name_xfmr)
	XlateFuncBind("YangToDb_intf_routed_vlan_name_xfmr", YangToDb_intf_routed_vlan_name_xfmr)
	XlateFuncBind("YangToDb_routed_vlan_ip_addr_xfmr", YangToDb_routed_vlan_ip_addr_xfmr)
	XlateFuncBind("DbToYang_routed_vlan_ip_addr_xfmr", DbToYang_routed_vlan_ip_addr_xfmr)

	XlateFuncBind("DbToYang_intf_cpu_xfmr", DbToYang_intf_cpu_xfmr)
	XlateFuncBind("DbToYang_intf_mgmt_xfmr", DbToYang_intf_mgmt_xfmr)
	XlateFuncBind("DbToYang_intf_oper_status_xfmr", DbToYang_intf_oper_status_xfmr)
	XlateFuncBind("DbToYang_intf_description_xfmr", DbToYang_intf_description_xfmr)
	XlateFuncBind("DbToYang_pins_ifindex_xfmr", DbToYang_pins_ifindex_xfmr)
	XlateFuncBind("DbToYang_intf_ipv4_counters_xfmr", DbToYang_intf_ipv4_counters_xfmr)
	XlateFuncBind("DbToYang_intf_ipv6_counters_xfmr", DbToYang_intf_ipv6_counters_xfmr)
	XlateFuncBind("DbToYang_intf_eth_mac_address_xfmr", DbToYang_intf_eth_mac_address_xfmr)
}

const (
	PORT_ADMIN_STATUS = "admin_status"
	PORT_SPEED        = "speed"
	PORT_AUTONEG      = "autoneg"

	PORTCHANNEL_INTERFACE_TN = "PORTCHANNEL_INTERFACE"
	PORTCHANNEL_MEMBER_TN    = "PORTCHANNEL_MEMBER"
	DEFAULT_MTU              = "9100"

	INTF_TABLE_TN     = "INTF_TABLE"
	VLAN_TN           = "VLAN"
	VLAN_MEMBER_TN    = "VLAN_MEMBER"
	VLAN_INTERFACE_TN = "VLAN_INTERFACE"
)

const (
	PIPE        = "|"
	COLON       = ":"
	ETHERNET    = "Eth"
	PORTCHANNEL = "PortChannel"
	VLAN        = "Vlan"
	CPU         = "CPU"
)

const (
	HARDWARE_PORT       = "hardware-port"
	PORT_INDEX          = "index"
	PORT_OPER_STATUS    = "oper_status"
	PORT_MAC_ADDR       = "mac-address"
	PORTCHANNEL_TN      = "PORTCHANNEL"
	LAG_TABLE_TN        = "LAG_TABLE"
	LAG_MEMBER_TABLE_TN = "LAG_MEMBER_TABLE"
)

type TblData struct {
	portTN   string
	memberTN string
	intfTN   string
	keySep   string
}

type PopulateIntfCounters func(inParams XfmrParams, itfName string, counters interface{}) error

type CounterData struct {
	OIDTN            string
	CountersTN       string
	PopulateCounters PopulateIntfCounters
}

type IntfTblData struct {
	cfgDb       TblData
	appDb       TblData
	stateDb     TblData
	CountersHdl CounterData
}

var IntfTypeTblMap = map[E_InterfaceType]IntfTblData{
	IntfTypeEthernet: IntfTblData{
		cfgDb:       TblData{portTN: "PORT", intfTN: "INTERFACE", keySep: PIPE},
		appDb:       TblData{portTN: "PORT_TABLE", intfTN: "INTF_TABLE", keySep: COLON},
		stateDb:     TblData{portTN: "PORT_TABLE", intfTN: "INTERFACE_TABLE", keySep: PIPE},
		CountersHdl: CounterData{OIDTN: "COUNTERS_PORT_NAME_MAP", CountersTN: "COUNTERS", PopulateCounters: populatePortCounters},
	},
	IntfTypePortChannel: IntfTblData{
		cfgDb:   TblData{portTN: "PORTCHANNEL", intfTN: "PORTCHANNEL_INTERFACE", memberTN: "PORTCHANNEL_MEMBER", keySep: PIPE},
		appDb:   TblData{portTN: "LAG_TABLE", intfTN: "INTF_TABLE", keySep: COLON, memberTN: "LAG_MEMBER_TABLE"},
		stateDb: TblData{portTN: "LAG_TABLE", intfTN: "INTERFACE_TABLE", keySep: PIPE},
	},
	IntfTypeVlan: IntfTblData{
		cfgDb: TblData{portTN: "VLAN", memberTN: "VLAN_MEMBER", intfTN: "VLAN_INTERFACE", keySep: PIPE},
		appDb: TblData{portTN: "VLAN_TABLE", memberTN: "VLAN_MEMBER_TABLE", intfTN: "INTF_TABLE", keySep: COLON},
	},
	IntfTypeCpu: IntfTblData{
		cfgDb:       TblData{portTN: "CPU_PORT", keySep: PIPE},
		appDb:       TblData{portTN: "PORT_TABLE", keySep: COLON},
		stateDb:     TblData{portTN: "PORT_TABLE", keySep: PIPE},
		CountersHdl: CounterData{OIDTN: "COUNTERS_PORT_NAME_MAP", CountersTN: "COUNTERS", PopulateCounters: populatePortCounters},
	},
}

var dbIdToTblMap = map[db.DBNum][]string{
	db.ConfigDB: {"PORT", "PORTCHANNEL", "VLAN", "CPU_PORT"},
	db.ApplDB:   {"PORT_TABLE", "LAG_TABLE"},
	db.StateDB:  {"PORT_TABLE", "LAG_TABLE"},
}

var intfOCToSpeedMap = map[ocbinds.E_OpenconfigIfEthernet_ETHERNET_SPEED]string{
	ocbinds.OpenconfigIfEthernet_ETHERNET_SPEED_SPEED_10MB:   "10",
	ocbinds.OpenconfigIfEthernet_ETHERNET_SPEED_SPEED_100MB:  "100",
	ocbinds.OpenconfigIfEthernet_ETHERNET_SPEED_SPEED_1GB:    "1000",
	ocbinds.OpenconfigIfEthernet_ETHERNET_SPEED_SPEED_2500MB: "2500",
	ocbinds.OpenconfigIfEthernet_ETHERNET_SPEED_SPEED_5GB:    "5000",
	ocbinds.OpenconfigIfEthernet_ETHERNET_SPEED_SPEED_10GB:   "10000",
	ocbinds.OpenconfigIfEthernet_ETHERNET_SPEED_SPEED_25GB:   "25000",
	ocbinds.OpenconfigIfEthernet_ETHERNET_SPEED_SPEED_40GB:   "40000",
	ocbinds.OpenconfigIfEthernet_ETHERNET_SPEED_SPEED_50GB:   "50000",
	ocbinds.OpenconfigIfEthernet_ETHERNET_SPEED_SPEED_100GB:  "100000",
	ocbinds.OpenconfigIfEthernet_ETHERNET_SPEED_SPEED_200GB:  "200000",
	ocbinds.OpenconfigIfEthernet_ETHERNET_SPEED_SPEED_400GB:  "400000",
	ocbinds.OpenconfigIfEthernet_ETHERNET_SPEED_SPEED_800GB:  "800000",
}

type E_InterfaceType int64

const (
	IntfTypeUnset       E_InterfaceType = 0
	IntfTypeEthernet    E_InterfaceType = 1
	IntfTypePortChannel E_InterfaceType = 2
	IntfTypeVlan        E_InterfaceType = 3
	IntfTypeCpu         E_InterfaceType = 4
)

type E_InterfaceSubType int64

const (
	IntfSubTypeUnset E_InterfaceSubType = 0
)

func getIntfTypeByName(name string) (E_InterfaceType, E_InterfaceSubType, error) {

	var err error
	if strings.HasPrefix(name, ETHERNET) {
		return IntfTypeEthernet, IntfSubTypeUnset, err
	} else if strings.HasPrefix(name, PORTCHANNEL) {
		return IntfTypePortChannel, IntfSubTypeUnset, err
	} else if strings.HasPrefix(name, VLAN) {
		return IntfTypeVlan, IntfSubTypeUnset, err
	} else if strings.HasPrefix(name, CPU) {
		return IntfTypeCpu, IntfSubTypeUnset, err
	} else {
		err = errors.New("Interface name prefix not matched with supported types")
		return IntfTypeUnset, IntfSubTypeUnset, err
	}
}

func getIntfsRoot(s *ygot.GoStruct) *ocbinds.OpenconfigInterfaces_Interfaces {
	deviceObj := (*s).(*ocbinds.Device)
	return deviceObj.Interfaces
}

func getPortTableNameByDBId(intftbl IntfTblData, curDb db.DBNum) (string, error) {

	tblName := intftbl.cfgDb.portTN

	switch curDb {
	case db.ApplDB:
		tblName = intftbl.appDb.portTN
	case db.StateDB:
		tblName = intftbl.stateDb.portTN
	}

	return tblName, nil
}

/* Perform action based on the operation and Interface type wrt Interface name key */
/* It should handle only Interface name key xfmr operations */
func performIfNameKeyXfmrOp(inParams *XfmrParams, requestUriPath *string, ifName *string, ifType E_InterfaceType, subintfid uint32) error {
	var err error
	switch inParams.oper {
	case DELETE:
		if strings.HasPrefix(*requestUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface") && subintfid != 0 {
			errStr := "Subinterfaces not supported"
			log.Error(errStr)
			return tlerr.NotSupported(errStr)
		}

		if *requestUriPath == "/openconfig-interfaces:interfaces/interface" {
			switch ifType {
			case IntfTypeVlan:
				/* VLAN Interface Delete Handling */
				/* Update the map for VLAN and VLAN MEMBER table */
				err := deleteVlanIntfAndMembers(inParams, ifName)
				if err != nil {
					log.Warningf("Deleting VLAN: %s failed! Err:%v", *ifName, err)
					return tlerr.InvalidArgsError{Format: err.Error()}
				}
			case IntfTypePortChannel:
				err := deleteLagIntfAndMembers(inParams, ifName)
				if err != nil {
					log.Errorf("Deleting LAG: %s failed! Err:%v", *ifName, err)
					return tlerr.InvalidArgsError{Format: err.Error()}
				}
			case IntfTypeEthernet:
				err = validateIntfExists(inParams.d, IntfTypeTblMap[IntfTypeEthernet].cfgDb.portTN, *ifName)
				if err != nil {
					// Not returning error from here since mgmt infra will return "Resource not found" error in case of non existence entries
					return nil
				}
				errStr := "Physical Interface: " + *ifName + " cannot be deleted"
				err = tlerr.InvalidArgsError{Format: errStr}
				return err
			default:
				errStr := "Invalid interface for delete:" + *ifName
				log.Error(errStr)
				return tlerr.InvalidArgsError{Format: errStr}
			}

		}
	case CREATE:
		fallthrough
	case UPDATE, REPLACE:
		if ifType == IntfTypeEthernet {
			err = validateIntfExists(inParams.d, IntfTypeTblMap[IntfTypeEthernet].cfgDb.portTN, *ifName)
			if err != nil { // Invalid Physical interface
				errStr := "Interface " + *ifName + " cannot be configured."
				return tlerr.InvalidArgsError{Format: errStr}
			}
			if inParams.oper == REPLACE {
				if strings.Contains(*requestUriPath, "/openconfig-interfaces:interfaces/interface") {
					if strings.Contains(*requestUriPath, "openconfig-if-ethernet:ethernet/openconfig-vlan:switched-vlan") {
						if log.V(3) {
							log.Infof("allow replace operation for switched-vlan")
						}
					} else {
						// OC interfaces yang does not have attributes to set Physical interface critical attributes like speed, alias, lanes, index.
						// Replace/PUT request without the critical attributes would end up in deletion of the same in PORT table, which cannot be allowed.
						// Hence block the Replace/PUT request for Physical interfaces alone.
						err_str := "Replace/PUT request not allowed for Physical interfaces"
						return tlerr.NotSupported(err_str)
					}
				}
			}
		}
	}
	return err
}

/* Validate interface in L3 mode, if true return error */
func validateL3ConfigExists(d *db.DB, ifName *string) error {
	intfType, _, ierr := getIntfTypeByName(*ifName)
	if intfType == IntfTypeUnset || ierr != nil {
		return errors.New("Invalid interface type IntfTypeUnset")
	}
	intTbl := IntfTypeTblMap[intfType]
	IntfMapObj, err := d.GetEntry(&db.TableSpec{Name: intTbl.cfgDb.intfTN}, db.Key{Comp: []string{*ifName}})
	if err == nil && IntfMapObj.IsPopulated() {
		errStr := "L3 Configuration exists for Interface: " + *ifName

		// L3 config exists if interface in interface table
		return tlerr.InvalidArgsError{Format: errStr}
	}
	return nil
}

func processIntfTableRemoval(d *db.DB, ifName string, tblName string, intfMap map[string]db.Value) {
	intfKey, _ := d.GetKeysByPattern(&db.TableSpec{Name: tblName}, "*"+ifName)
	if len(intfKey) != 0 {
		key := ifName
		intfMap[key] = db.Value{Field: map[string]string{}}
	}
}

/* Validate whether intf exists in DB */
func validateIntfExists(d *db.DB, intfTs string, ifName string) error {
	if len(ifName) == 0 {
		return errors.New("Length of Interface name is zero")
	}

	entry, err := d.GetEntry(&db.TableSpec{Name: intfTs}, db.Key{Comp: []string{ifName}})
	if err != nil || !entry.IsPopulated() {
		errStr := "Invalid Interface:" + ifName
		if log.V(3) {
			log.Error(errStr)
		}
		return tlerr.InvalidArgsError{Format: errStr}
	}
	return nil
}

func updateDefaultMtu(inParams *XfmrParams, ifName *string, ifType E_InterfaceType, resMap map[string]string) error {
	var err error
	subOpMap := make(map[db.DBNum]map[string]map[string]db.Value)
	intfMap := make(map[string]map[string]db.Value)

	intTbl := IntfTypeTblMap[ifType]
	resMap["mtu"] = DEFAULT_MTU

	intfMap[intTbl.cfgDb.portTN] = make(map[string]db.Value)
	intfMap[intTbl.cfgDb.portTN][*ifName] = db.Value{Field: resMap}

	subOpMap[db.ConfigDB] = intfMap
	inParams.subOpDataMap[UPDATE] = &subOpMap
	return err
}

func getDbToYangSpeed(speed string) (ocbinds.E_OpenconfigIfEthernet_ETHERNET_SPEED, error) {
	portSpeed := ocbinds.OpenconfigIfEthernet_ETHERNET_SPEED_SPEED_UNKNOWN
	var err error = errors.New("Not found in port speed map")
	for k, v := range intfOCToSpeedMap {
		if speed == v {
			portSpeed = k
			err = nil
		}
	}
	return portSpeed, err
}

// getNormalizedIpStr takes an IP address as a string and returns a normalized version of the IP address.
// For e.g. It converts (fd:aa:0:0:01 ==> fd:aa::1), (12.01.01.02 ==> 12.1.1.2)
// If the input IP is not a valid IP address, the function returns an error.
func getNormalizedIpStr(ip string) (string, error) {
	ipAddr := net.ParseIP(ip)
	if ipAddr == nil {
		return "", errors.New("Invalid IP : " + ip)
	}
	return ipAddr.String(), nil
}

var intf_table_xfmr TableXfmrFunc = func(inParams XfmrParams) ([]string, error) {
	var tblList []string
	var err error

	pathInfo := NewPathInfo(inParams.uri)

	targetUriPath := pathInfo.YangPath
	targetUriXpath, _, _ := XfmrRemoveXPATHPredicates(targetUriPath)

	ifName := pathInfo.Var("name")

	if ifName == "" {
		log.Info("TableXfmrFunc - intf_table_xfmr Intf key is not present")

		if _, ok := dbIdToTblMap[inParams.curDb]; !ok {
			if log.V(3) {
				log.Info("TableXfmrFunc - intf_table_xfmr db id entry not present")
			}
			return tblList, errors.New("Key not present")
		} else {
			return dbIdToTblMap[inParams.curDb], nil
		}
	}

	if (ifName == "*") && (inParams.oper == SUBSCRIBE) {
		log.Info("intf_table_xfmr * ifName subscribe with targetUriPath ", targetUriPath)

		if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/config") {
			tblList = append(tblList, "PORT", "PORTCHANNEL", "VLAN")
		} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/state") {
			tblList = append(tblList, "PORT_TABLE", "LAG_TABLE", "VLAN_TABLE")
		} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-if-aggregate:aggregation/config") {
			tblList = append(tblList, "PORTCHANNEL")
		} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-vlan:routed-vlan/openconfig-ip:ipv6/config") {
			tblList = append(tblList, "VLAN_INTERFACE")
		} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-vlan:routed-vlan/openconfig-ip:ipv6/state") {
			tblList = append(tblList, "VLAN_INTERFACE")
		} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/state") {
			tblList = append(tblList, "PORT_TABLE")
		} else {
			if _, ok := dbIdToTblMap[inParams.curDb]; !ok {
				if log.V(3) {
					log.Info("TableXfmrFunc - intf_table_xfmr db id entry not present")
				}
				return tblList, errors.New("Key not present")
			} else {
				return dbIdToTblMap[inParams.curDb], nil
			}
		}

		log.Infof("intf_table_xfmr for * ifName tbllist %v", tblList)
		return tblList, nil
	}

	intfType, _, ierr := getIntfTypeByName(ifName)
	if intfType == IntfTypeUnset || ierr != nil {
		return tblList, errors.New("Invalid interface type IntfTypeUnset")
	}
	intTbl := IntfTypeTblMap[intfType]
	if log.V(3) {
		log.Info("TableXfmrFunc - targetUriPath : ", targetUriPath)
		log.Info("TableXfmrFunc - targetUriXpath : ", targetUriXpath)
	}

	if intfType == IntfTypeVlan {
		if strings.Contains(inParams.requestUri, "subinterfaces") {
			return tblList, errors.New("subinterfaces subtree is not valid for Vlan interface")
		}
	} else {
		if strings.Contains(inParams.requestUri, "openconfig-vlan:routed-vlan") {
			return tblList, errors.New("routed-vlan subtree is not valid for non-Vlan interface")
		}
	}

	if inParams.oper == DELETE && (targetUriXpath == "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv4" ||
		targetUriXpath == "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv6") {
		errStr := "DELETE operation not allowed on this container"
		return tblList, tlerr.NotSupportedError{AppTag: "invalid-value", Path: "", Format: errStr}

	} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/config") {
		tblList = append(tblList, intTbl.cfgDb.portTN)

	} else if intfType != IntfTypeEthernet &&
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet") {
		//Checking interface type at container level, if not Ethernet type return nil
		return nil, nil
	} else if intfType != IntfTypePortChannel &&
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-if-aggregate:aggregation") {
		//Checking interface type at container level, if not PortChannel type return nil
		return nil, nil
	} else if intfType != IntfTypeVlan &&
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-vlan:routed-vlan") {
		//Checking interface type at container level, if not Vlan type return nil
		return nil, nil
	} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/state/counters") {
		tblList = append(tblList, "NONE")
	} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/state") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/ethernet/state") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/state") {
		tblList = append(tblList, intTbl.appDb.portTN)
	} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv4/addresses/address/config") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv4/addresses/address/config") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv6/addresses/address/config") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv6/addresses/address/config") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv6/config") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv6/config") {
		tblList = append(tblList, intTbl.cfgDb.intfTN)
	} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv4/addresses/address/state") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv4/addresses/address/state") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv6/addresses/address/state") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv6/addresses/address/state") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv6/state") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv6/state") {
		tblList = append(tblList, intTbl.appDb.intfTN)
	} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv4/addresses") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv4/addresses") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv6/addresses") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv6/addresses") {
		tblList = append(tblList, intTbl.cfgDb.intfTN)
	} else if inParams.oper == GET && strings.HasPrefix(targetUriXpath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv4/neighbors") ||
		strings.HasPrefix(targetUriXpath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv6/neighbors") {
		tblList = append(tblList, "NONE")
	} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-vlan:routed-vlan") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/routed-vlan") {
		if IntfTypeVlan == intfType {
			if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-vlan:routed-vlan/openconfig-if-ip:ipv4/addresses/address/config") ||
				strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-vlan:routed-vlan/openconfig-if-ip:ipv6/addresses/address/config") ||
				strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/routed-vlan/ipv4/addresses/address/config") ||
				strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/routed-vlan/ipv6/addresses/address/config") {
				tblList = append(tblList, intTbl.cfgDb.intfTN)
			} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-vlan:routed-vlan/openconfig-if-ip:ipv4/addresses/address/state") ||
				strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-vlan:routed-vlan/openconfig-if-ip:ipv6/addresses/address/state") ||
				strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-vlan:routed-vlan/openconfig-if-ip:ipv6/state") ||
				strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/routed-vlan/ipv4/addresses/address/state") ||
				strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/routed-vlan/ipv6/addresses/address/state") ||
				strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/routed-vlan/ipv6/state") {
				tblList = append(tblList, intTbl.appDb.intfTN)
			} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-vlan:routed-vlan/openconfig-if-ip:ipv4/addresses") ||
				strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-vlan:routed-vlan/openconfig-if-ip:ipv6/addresses") ||
				strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/routed-vlan/ipv4/addresses") ||
				strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/routed-vlan/ipv6/addresses") {
				tblList = append(tblList, intTbl.cfgDb.intfTN)
			} else {
				tblList = append(tblList, intTbl.cfgDb.intfTN)
			}
		}
	} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/ethernet") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet") {
		if inParams.oper != DELETE {
			tblList = append(tblList, intTbl.cfgDb.portTN)
		}
	} else if targetUriPath == "/openconfig-interfaces:interfaces/interface" {
		tblList = append(tblList, intTbl.cfgDb.portTN)
	} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface") {
		if inParams.oper != DELETE {
			tblList = append(tblList, intTbl.cfgDb.portTN)
		}
	} else {
		err = errors.New("Invalid URI")
	}

	if log.V(3) {
		log.Infof("TableXfmrFunc - Uri: (%v), targetUriPath: %s, tblList: (%v)", inParams.uri, targetUriPath, tblList)
	}

	return tblList, err
}

var YangToDb_intf_tbl_key_xfmr KeyXfmrYangToDb = func(inParams XfmrParams) (string, error) {
	var err error

	pathInfo := NewPathInfo(inParams.uri)
	reqpathInfo := NewPathInfo(inParams.requestUri)
	requestUriPath := reqpathInfo.YangPath

	log.Infof("YangToDb_intf_tbl_key_xfmr: inParams.uri: %s, pathInfo: %s, inParams.requestUri: %s", inParams.uri, pathInfo, requestUriPath)

	ifName := pathInfo.Var("name")
	idx := reqpathInfo.Var("index")
	var i32 uint32
	i32 = 0

	if idx != "" {
		i64, _ := strconv.ParseUint(idx, 10, 32)
		i32 = uint32(i64)
	}

	log.Infof("YangToDb_intf_tbl_key_xfmr: i32: %s", i32)

	if i32 != 0 {
		err_str := "Subinterfaces not supported"
		return ifName, tlerr.NotSupported(err_str)
	}

	if ifName == "*" {
		return ifName, nil
	}

	if ifName != "" {
		log.Info("YangToDb_intf_tbl_key_xfmr: ifName: ", ifName)
		intfType, _, ierr := getIntfTypeByName(ifName)
		if ierr != nil {
			log.Errorf("Extracting Interface type for Interface: %s failed!", ifName)
			return "", tlerr.New(ierr.Error())
		}
		err = performIfNameKeyXfmrOp(&inParams, &requestUriPath, &ifName, intfType, i32)
		if err != nil {
			return "", tlerr.InvalidArgsError{Format: err.Error()}
		}
	}
	return ifName, err
}

var DbToYang_intf_tbl_key_xfmr KeyXfmrDbToYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	/* Code for DBToYang - Key xfmr. */
	if log.V(3) {
		log.Info("Entering DbToYang_intf_tbl_key_xfmr")
	}
	res_map := make(map[string]interface{})

	pathInfo := NewPathInfo(inParams.uri)
	reqpathInfo := NewPathInfo(inParams.requestUri)
	requestUriPath := reqpathInfo.YangPath

	log.Infof("DbToYang_intf_tbl_key_xfmr: inParams.uri: %s, pathInfo: %s, inParams.requestUri: %s", inParams.uri, pathInfo, requestUriPath)
	idx := reqpathInfo.Var("index")
	var i32 uint32
	i32 = 0

	if idx != "" {
		i64, _ := strconv.ParseUint(idx, 10, 32)
		i32 = uint32(i64)
	}

	log.Infof("DbToYang_intf_tbl_key_xfmr: i32: %s", i32)

	if i32 != 0 {
		err_str := "Subinterfaces not supported"
		return res_map, tlerr.NotSupported(err_str)
	}
	log.Info("DbToYang_intf_tbl_key_xfmr: Interface Name = ", inParams.key)
	res_map["name"] = inParams.key

	return res_map, nil
}

var DbToYang_intf_admin_status_xfmr FieldXfmrDbtoYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	var err error
	result := make(map[string]interface{})

	data := (*inParams.dbDataMap)[inParams.curDb]

	intfType, _, ierr := getIntfTypeByName(inParams.key)
	if intfType == IntfTypeUnset || ierr != nil {
		log.Info("DbToYang_intf_admin_status_xfmr - Invalid interface type IntfTypeUnset")
		return result, errors.New("Invalid interface type IntfTypeUnset")
	}
	intTbl := IntfTypeTblMap[intfType]

	tblName, _ := getPortTableNameByDBId(intTbl, inParams.curDb)
	if _, ok := data[tblName]; !ok {
		log.Info("DbToYang_intf_admin_status_xfmr table not found : ", tblName)
		return result, errors.New("table not found : " + tblName)
	}
	pTbl := data[tblName]
	if _, ok := pTbl[inParams.key]; !ok {
		log.Info("DbToYang_intf_admin_status_xfmr Interface not found : ", inParams.key)
		return result, errors.New("Interface not found : " + inParams.key)
	}
	prtInst := pTbl[inParams.key]
	adminStatus, ok := prtInst.Field[PORT_ADMIN_STATUS]
	var status ocbinds.E_OpenconfigInterfaces_Interfaces_Interface_State_AdminStatus
	if ok {
		if adminStatus == "up" {
			status = ocbinds.OpenconfigInterfaces_Interfaces_Interface_State_AdminStatus_UP
		} else {
			status = ocbinds.OpenconfigInterfaces_Interfaces_Interface_State_AdminStatus_DOWN
		}
		result["admin-status"] = ocbinds.E_OpenconfigInterfaces_Interfaces_Interface_State_AdminStatus.ΛMap(status)["E_OpenconfigInterfaces_Interfaces_Interface_State_AdminStatus"][int64(status)].Name
	} else {
		log.Info("Admin status field not found in DB")
	}

	return result, err
}

var YangToDb_intf_enabled_xfmr FieldXfmrYangToDb = func(inParams XfmrParams) (map[string]string, error) {
	res_map := make(map[string]string)
	intfsObj := getIntfsRoot(inParams.ygRoot)
	if intfsObj == nil || len(intfsObj.Interface) < 1 {
		return res_map, nil
	}

	enabled, _ := inParams.param.(*bool)
	var enStr string
	if *enabled {
		enStr = "up"
	} else {
		enStr = "down"
	}
	res_map[PORT_ADMIN_STATUS] = enStr

	return res_map, nil
}

var DbToYang_intf_enabled_xfmr FieldXfmrDbtoYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	var err error
	result := make(map[string]interface{})

	data := (*inParams.dbDataMap)[inParams.curDb]

	intfType, _, ierr := getIntfTypeByName(inParams.key)
	if intfType == IntfTypeUnset || ierr != nil {
		log.Info("DbToYang_intf_enabled_xfmr - Invalid interface type IntfTypeUnset")
		return result, errors.New("Invalid interface type IntfTypeUnset")
	}

	if intfType == IntfTypeCpu {
		return nil, errors.New("DbToYang_intf_enabled_xfmr: Invalid Interface Type")
	}
	intTbl := IntfTypeTblMap[intfType]

	tblName, _ := getPortTableNameByDBId(intTbl, inParams.curDb)
	if _, ok := data[tblName]; !ok {
		log.Info("DbToYang_intf_enabled_xfmr table not found : ", tblName)
		return result, errors.New("table not found : " + tblName)
	}

	pTbl := data[tblName]
	if _, ok := pTbl[inParams.key]; !ok {
		log.Info("DbToYang_intf_enabled_xfmr Interface not found : ", inParams.key)
		return result, errors.New("Interface not found : " + inParams.key)
	}
	prtInst := pTbl[inParams.key]
	adminStatus, ok := prtInst.Field[PORT_ADMIN_STATUS]
	if ok {
		if adminStatus == "up" {
			result["enabled"] = true
		} else {
			result["enabled"] = false
		}
	} else {
		log.Info("Admin status field not found in DB")
	}
	return result, err
}

func removeDuplicateStr(strSlice []string) []string {
	allKeys := make(map[string]bool)
	list := []string{}
	for _, item := range strSlice {
		if _, value := allKeys[item]; !value {
			allKeys[item] = true
			list = append(list, item)
		}
	}
	return list
}

var YangToDb_intf_name_xfmr FieldXfmrYangToDb = func(inParams XfmrParams) (map[string]string, error) {
	res_map := make(map[string]string)
	var err error

	pathInfo := NewPathInfo(inParams.uri)
	ifName := pathInfo.Var("name")

	if strings.HasPrefix(ifName, VLAN) {
		vlanId := ifName[len("Vlan"):]
		res_map["vlanid"] = vlanId
	} else if strings.HasPrefix(ifName, PORTCHANNEL) {
		res_map["NULL"] = "NULL"
	} else if strings.HasPrefix(ifName, ETHERNET) {
		res_map["NULL"] = "NULL"
	}
	log.Info("YangToDb_intf_name_xfmr: res_map:", res_map)
	return res_map, err
}

var DbToYang_intf_name_xfmr FieldXfmrDbtoYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	res_map := make(map[string]interface{})

	pathInfo := NewPathInfo(inParams.uri)
	ifName := pathInfo.Var("name")
	log.Info("DbToYang_intf_name_xfmr: Interface Name = ", ifName)
	res_map["name"] = ifName
	return res_map, nil
}

var YangToDb_intf_mtu_xfmr FieldXfmrYangToDb = func(inParams XfmrParams) (map[string]string, error) {
	res_map := make(map[string]string)
	var ifName string
	intfsObj := getIntfsRoot(inParams.ygRoot)
	if intfsObj == nil || len(intfsObj.Interface) < 1 {
		return res_map, nil
	} else {
		for infK := range intfsObj.Interface {
			ifName = infK
		}
	}
	intfType, _, _ := getIntfTypeByName(ifName)

	if inParams.oper == DELETE {
		log.Infof("Updating the Interface: %s with default MTU", ifName)
		/* Note: For the mtu delete request, res_map with delete operation and
		   subOp map with update operation (default MTU value) is filled. This is because, transformer default
		   updates the result DS for delete oper with table and key. This needs to be fixed by transformer
		   for deletion of an attribute */
		err := updateDefaultMtu(&inParams, &ifName, intfType, res_map)
		if err != nil {
			log.Errorf("Updating Default MTU for Interface: %s failed", ifName)
			return res_map, err
		}
		return res_map, nil
	}
	// Handles all the operations other than Delete
	intfTypeVal, _ := inParams.param.(*uint16)
	intTypeValStr := strconv.FormatUint(uint64(*intfTypeVal), 10)

	if IntfTypePortChannel == intfType {
		/* Apply the MTU to all the portchannel member ports */
		updateMemberPortsMtu(&inParams, &ifName, &intTypeValStr)
	} else if IntfTypeEthernet == intfType {
		/* Do not allow MTU configuration on a portchannel member port */
		lagId, _ := retrievePortChannelAssociatedWithIntf(&inParams, &ifName)
		if lagId != nil {
			log.Infof("%s is member of %s", ifName, *lagId)
			errStr := "Configuration not allowed when port is member of Portchannel."
			return nil, tlerr.InvalidArgsError{Format: errStr}
		}
	}

	res_map["mtu"] = intTypeValStr
	return res_map, nil
}

var DbToYang_intf_mtu_xfmr FieldXfmrDbtoYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	var err error
	result := make(map[string]interface{})

	data := (*inParams.dbDataMap)[inParams.curDb]

	intfType, _, ierr := getIntfTypeByName(inParams.key)
	if intfType == IntfTypeUnset || ierr != nil {
		log.Info("DbToYang_intf_mtu_xfmr - Invalid interface type IntfTypeUnset")
		return result, errors.New("Invalid interface type IntfTypeUnset")
	}

	intTbl := IntfTypeTblMap[intfType]

	tblName, _ := getPortTableNameByDBId(intTbl, inParams.curDb)
	if _, ok := data[tblName]; !ok {
		log.Info("DbToYang_intf_mtu_xfmr table not found : ", tblName)
		return result, errors.New("table not found : " + tblName)
	}

	pTbl := data[tblName]
	if _, ok := pTbl[inParams.key]; !ok {
		log.Info("DbToYang_intf_mtu_xfmr Interface not found : ", inParams.key)
		return result, errors.New("Interface not found : " + inParams.key)
	}
	prtInst := pTbl[inParams.key]
	mtuStr, ok := prtInst.Field["mtu"]
	if ok {
		mtuVal, err := strconv.ParseUint(mtuStr, 10, 16)
		if err != nil {
			return result, err
		}
		result["mtu"] = mtuVal
	}
	return result, err
}

// YangToDb_intf_eth_port_config_xfmr handles port-speed, auto-neg, and aggregate-id config.
var YangToDb_intf_eth_port_config_xfmr SubTreeXfmrYangToDb = func(inParams XfmrParams) (map[string]map[string]db.Value, error) {
	var err error
	var lagStr string
	memMap := make(map[string]map[string]db.Value)

	pathInfo := NewPathInfo(inParams.uri)
	requestUriPath := (NewPathInfo(inParams.requestUri)).YangPath
	uriIfName := pathInfo.Var("name")
	ifName := uriIfName

	intfType, _, err := getIntfTypeByName(ifName)
	if err != nil {
		errStr := "Invalid Interface"
		err = tlerr.InvalidArgsError{Format: errStr}
		return nil, err
	}
	if IntfTypeVlan == intfType {
		return memMap, nil
	}

	intfsObj := getIntfsRoot(inParams.ygRoot)
	intfObj := intfsObj.Interface[uriIfName]

	// Need to differentiate between config container delete and any other attribute delete
	if inParams.oper == DELETE {
		/* Handles 3 cases
		   case 1: Deletion request at top-level container / list
		   case 2: Deletion request at ethernet container level
		   case 3: Deletion request at ethernet/config container level */

		//case 1
		if intfObj.Ethernet == nil ||
			//case 2
			intfObj.Ethernet.Config == nil ||
			//case 3
			(intfObj.Ethernet.Config != nil && requestUriPath == "/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/config") {

			// Delete all the Vlans for Interface and member port removal from port-channel
			lagId, err := retrievePortChannelAssociatedWithIntf(&inParams, &ifName)
			if lagId != nil {
				log.Infof("%s is member of %s", ifName, *lagId)
			}
			if err != nil {
				errStr := "Retrieveing PortChannel associated with Interface: " + ifName + " failed!"
				return nil, errors.New(errStr)
			}
			if lagId != nil {
				lagStr = *lagId
				intTbl := IntfTypeTblMap[IntfTypePortChannel]
				tblName, _ := getMemTableNameByDBId(intTbl, inParams.curDb)

				m := make(map[string]string)
				value := db.Value{Field: m}
				m["NULL"] = "NULL"
				intfKey := lagStr + "|" + ifName
				if _, ok := memMap[tblName]; !ok {
					memMap[tblName] = make(map[string]db.Value)
				}
				memMap[tblName][intfKey] = value
			}
			return memMap, err
		}
	}

	/* Handle AggregateId config */
	if intfObj.Ethernet.Config.AggregateId != nil {
		if !strings.HasPrefix(ifName, ETHERNET) {
			return nil, errors.New("Invalid config request")
		}
		intTbl := IntfTypeTblMap[IntfTypePortChannel]
		tblName, _ := getMemTableNameByDBId(intTbl, inParams.curDb)

		switch inParams.oper {
		case CREATE:
			fallthrough
		case REPLACE:
			fallthrough
		case UPDATE:
			log.Info("Add member port")
			lagId := intfObj.Ethernet.Config.AggregateId
			lagStr = *lagId

			intfType, _, err := getIntfTypeByName(ifName)
			if intfType != IntfTypeEthernet || err != nil {
				intfTypeStr := strconv.Itoa(int(intfType))
				errStr := "Invalid interface type" + intfTypeStr
				log.Error(errStr)
				return nil, tlerr.InvalidArgsError{Format: errStr}
			}
			/* Check if PortChannel exists */
			err = validateIntfExists(inParams.d, intTbl.cfgDb.portTN, lagStr)
			if err != nil {
				return nil, err
			}

		case DELETE:
			lagId, err := retrievePortChannelAssociatedWithIntf(&inParams, &ifName)
			if lagId != nil {
				log.Infof("%s is member of %s", ifName, *lagId)
			}
			if lagId == nil || err != nil {
				return nil, nil
			}
			lagStr = *lagId
		} /* End of switch case */
		if len(lagStr) != 0 {
			m := make(map[string]string)
			value := db.Value{Field: m}
			m["NULL"] = "NULL"
			intfKey := lagStr + "|" + ifName
			if _, ok := memMap[tblName]; !ok {
				memMap[tblName] = make(map[string]db.Value)
			}
			memMap[tblName][intfKey] = value
		}
	}

	/* Handle PortSpeed config */
	if intfObj.Ethernet.Config.PortSpeed != 0 {
		res_map := make(map[string]string)
		value := db.Value{Field: res_map}
		intTbl := IntfTypeTblMap[intfType]

		portSpeed := intfObj.Ethernet.Config.PortSpeed
		val, ok := intfOCToSpeedMap[portSpeed]
		if ok {
			err = nil
			res_map[PORT_SPEED] = val
			res_map[PORT_AUTONEG] = "off"
		} else {
			err = tlerr.InvalidArgs("Invalid speed %s", val)
		}

		if err == nil {
			if _, ok := memMap[intTbl.cfgDb.portTN]; !ok {
				memMap[intTbl.cfgDb.portTN] = make(map[string]db.Value)
			}
			memMap[intTbl.cfgDb.portTN][ifName] = value
		}
	} else if requestUriPath == "/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/config/port-speed" {
		if inParams.oper == DELETE {
			err_str := "DELETE request not allowed for port-speed"
			return nil, tlerr.NotSupported(err_str)
		} else {
			log.Error("Unexpected oper ", inParams.oper)
		}
	}

	/* Prepare the map to handle multiple entries */
	res_map := make(map[string]string)
	value := db.Value{Field: res_map}

	/* Handle AutoNegotiate config */
	if intfObj.Ethernet.Config.AutoNegotiate != nil {
		if intfType == IntfTypeEthernet {
			intTbl := IntfTypeTblMap[intfType]
			autoNeg := intfObj.Ethernet.Config.AutoNegotiate
			var enStr string
			if *autoNeg {
				enStr = "on"
			} else {
				enStr = "off"
			}
			res_map[PORT_AUTONEG] = enStr

			if _, ok := memMap[intTbl.cfgDb.portTN]; !ok {
				memMap[intTbl.cfgDb.portTN] = make(map[string]db.Value)
			}
			memMap[intTbl.cfgDb.portTN][ifName] = value
		} else {
			return nil, errors.New("AutoNegotiate config not supported for given Interface type")
		}
	}

	return memMap, err
}

// DbToYang_intf_eth_port_config_xfmr is to handle DB to yang translation of port-speed, auto-neg and aggregate-id config.
var DbToYang_intf_eth_port_config_xfmr SubTreeXfmrDbToYang = func(inParams XfmrParams) error {
	var err error
	intfsObj := getIntfsRoot(inParams.ygRoot)
	pathInfo := NewPathInfo(inParams.uri)
	uriIfName := pathInfo.Var("name")
	ifName := uriIfName

	log.V(3).Infof("DbToYang_intf_eth_port_config_xfmr: Interface name : %s ", ifName)

	intfType, _, err := getIntfTypeByName(ifName)
	if err != nil {
		errStr := "Invalid Interface"
		err = tlerr.InvalidArgsError{Format: errStr}
		return err
	}
	intTbl := IntfTypeTblMap[intfType]
	tblName := intTbl.cfgDb.portTN
	entry, dbErr := inParams.dbs[db.ConfigDB].GetEntry(&db.TableSpec{Name: tblName}, db.Key{Comp: []string{ifName}})
	if dbErr != nil {
		errStr := "Invalid Interface"
		err = tlerr.InvalidArgsError{Format: errStr}
		return err
	}
	targetUriPath := pathInfo.YangPath
	if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/config") {
		get_cfg_obj := false
		var intfObj *ocbinds.OpenconfigInterfaces_Interfaces_Interface
		if intfsObj != nil && intfsObj.Interface != nil && len(intfsObj.Interface) > 0 {
			var ok bool = false
			if intfObj, ok = intfsObj.Interface[uriIfName]; !ok {
				intfObj, _ = intfsObj.NewInterface(uriIfName)
			}
			ygot.BuildEmptyTree(intfObj)
		} else {
			ygot.BuildEmptyTree(intfsObj)
			intfObj, _ = intfsObj.NewInterface(uriIfName)
			ygot.BuildEmptyTree(intfObj)
		}
		ygot.BuildEmptyTree(intfObj.Ethernet)
		ygot.BuildEmptyTree(intfObj.Ethernet.Config)

		if targetUriPath == "/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/config" {
			get_cfg_obj = true
		}
		var errStr string

		if get_cfg_obj || targetUriPath == "/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/config/openconfig-if-aggregate:aggregate-id" {
			is_id_populated := false
			intf_lagId, _ := retrievePortChannelAssociatedWithIntf(&inParams, &ifName)
			if intf_lagId != nil {
				if strings.HasPrefix(*intf_lagId, "PortChannel") {
					intfObj.Ethernet.Config.AggregateId = intf_lagId
					is_id_populated = true
				}
			}
			if !is_id_populated {
				errStr = "aggregate-id not set"
			}

			// subscribe for aggregate-id needs "Resource not found" for delete notification
			if (targetUriPath == "/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/config/openconfig-if-aggregate:aggregate-id") && (!is_id_populated) {
				err = tlerr.NotFoundError{Format: "Resource not found"}
				return err
			}
		}

		if entry.IsPopulated() {
			if get_cfg_obj || targetUriPath == "/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/config/auto-negotiate" {
				autoNeg, ok := entry.Field[PORT_AUTONEG]
				if ok {
					var oc_auto_neg bool
					if autoNeg == "on" || autoNeg == "true" {
						oc_auto_neg = true
					} else {
						oc_auto_neg = false
					}
					intfObj.Ethernet.Config.AutoNegotiate = &oc_auto_neg
				} else {
					errStr = "auto-negotiate not set"
				}
			}
			if get_cfg_obj || targetUriPath == "/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/config/port-speed" {
				speed, ok := entry.Field[PORT_SPEED]
				portSpeed := ocbinds.OpenconfigIfEthernet_ETHERNET_SPEED_UNSET
				if ok {
					portSpeed, err = getDbToYangSpeed(speed)
					intfObj.Ethernet.Config.PortSpeed = portSpeed
				} else {
					errStr = "port-speed not set"
				}
			}

		} else {
			errStr = "Attribute not set"
		}
		if !get_cfg_obj && errStr != "" {
			err = tlerr.InvalidArgsError{Format: errStr}
		}
	}

	return err
}

var Subscribe_intf_eth_port_config_xfmr SubTreeXfmrSubscribe = func(inParams XfmrSubscInParams) (XfmrSubscOutParams, error) {
	var err error
	var result XfmrSubscOutParams

	if inParams.subscProc == TRANSLATE_SUBSCRIBE {
		log.V(3).Info("Subscribe_intf_eth_port_config_xfmr: inParams.subscProc: ", inParams.subscProc)

		pathInfo := NewPathInfo(inParams.uri)
		targetUriPath := pathInfo.YangPath

		log.V(3).Infof("Subscribe_intf_eth_port_config_xfmr:- URI:%s pathinfo:%s ", inParams.uri, pathInfo.Path)
		log.V(3).Infof("Subscribe_intf_eth_port_config_xfmr:- Target URI path:%s", targetUriPath)

		// to handle the TRANSLATE_SUBSCRIBE
		result.nOpts = new(notificationOpts)
		result.nOpts.pType = OnChange
		result.nOpts.mInterval = 15
		result.isVirtualTbl = false
		result.needCache = true

		ifName := pathInfo.StringVar("name", "*")

		log.V(3).Info("Subscribe_intf_eth_port_config_xfmr: ifName: ", ifName)

		result.dbDataMap = RedisDbSubscribeMap{db.ConfigDB: {
			"PORT": {ifName: {"autoneg": "auto-negotiate", "speed": "port-speed"}}}}

		log.V(3).Info("Subscribe_intf_eth_port_config_xfmr: result ", result)
	}
	return result, err
}

var DbToYangPath_intf_eth_port_config_path_xfmr PathXfmrDbToYangFunc = func(params XfmrDbToYgPathParams) error {
	log.V(3).Info("DbToYangPath_intf_eth_port_config_path_xfmr: params: ", params)

	intfRoot := "/openconfig-interfaces:interfaces/interface"

	if params.tblName != "PORT" {
		log.Info("DbToYangPath_intf_eth_port_config_path_xfmr: from wrong table: ", params.tblName)
		return nil
	}

	if (params.tblName == "PORT") && (len(params.tblKeyComp) > 0) {
		params.ygPathKeys[intfRoot+"/name"] = params.tblKeyComp[0]
	} else {
		log.Info("DbToYangPath_intf_eth_port_config_path_xfmr, wrong param: tbl ", params.tblName, " key ", params.tblKeyComp)
		return nil
	}

	log.Info("DbToYangPath_intf_eth_port_config_path_xfmr: params.ygPathkeys: ", params.ygPathKeys)

	return nil
}

var DbToYang_intf_eth_auto_neg_xfmr FieldXfmrDbtoYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	var err error
	result := make(map[string]interface{})

	data := (*inParams.dbDataMap)[inParams.curDb]
	intfType, _, ierr := getIntfTypeByName(inParams.key)
	if intfType == IntfTypeUnset || ierr != nil {
		log.Info("DbToYang_intf_eth_auto_neg_xfmr - Invalid interface type IntfTypeUnset")
		return result, errors.New("Invalid interface type IntfTypeUnset")
	}
	if IntfTypeEthernet != intfType {
		return result, nil
	}
	intTbl := IntfTypeTblMap[intfType]

	tblName, _ := getPortTableNameByDBId(intTbl, inParams.curDb)
	pTbl := data[tblName]
	prtInst := pTbl[inParams.key]
	autoNeg, ok := prtInst.Field[PORT_AUTONEG]
	if ok {
		if autoNeg == "on" || autoNeg == "true" {
			result["auto-negotiate"] = true
		} else {
			result["auto-negotiate"] = false
		}
	} else {
		log.Info("auto-negotiate field not found in DB")
	}
	return result, err
}

var DbToYang_intf_eth_port_speed_xfmr FieldXfmrDbtoYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	var err error
	result := make(map[string]interface{})

	data := (*inParams.dbDataMap)[inParams.curDb]
	intfType, _, ierr := getIntfTypeByName(inParams.key)
	if intfType == IntfTypeUnset || ierr != nil {
		log.Info("DbToYang_intf_eth_port_speed_xfmr - Invalid interface type IntfTypeUnset")
		return result, errors.New("Invalid interface type IntfTypeUnset")
	}

	intTbl := IntfTypeTblMap[intfType]

	tblName, _ := getPortTableNameByDBId(intTbl, inParams.curDb)
	pTbl := data[tblName]
	prtInst := pTbl[inParams.key]
	speed, ok := prtInst.Field[PORT_SPEED]
	portSpeed := ocbinds.OpenconfigIfEthernet_ETHERNET_SPEED_UNSET
	if ok {
		portSpeed, err = getDbToYangSpeed(speed)
		result["port-speed"] = ocbinds.E_OpenconfigIfEthernet_ETHERNET_SPEED.ΛMap(portSpeed)["E_OpenconfigIfEthernet_ETHERNET_SPEED"][int64(portSpeed)].Name
	} else {
		log.Info("Speed field not found in DB")
	}

	return result, err
}

var DbToYang_intf_eth_aggr_id_xfmr = func(inParams XfmrParams) (map[string]interface{}, error) {
	var err error
	result := make(map[string]interface{})

	log.Info("DbToYang_intf_eth_aggr_id_xfmr, interface name ", inParams.key)

	intfType, _, ierr := getIntfTypeByName(inParams.key)
	if intfType == IntfTypeUnset || ierr != nil {
		log.Info("DbToYang_intf_eth_aggr_id_xfmr - Invalid interface type IntfTypeUnset")
		return result, errors.New("Invalid interface type IntfTypeUnset")
	}

	if IntfTypeEthernet != intfType {
		return result, nil
	}

	intf_lagId, _ := retrievePortChannelAssociatedWithIntf(&inParams, &inParams.key)
	if intf_lagId != nil {
		lagPrefix := "PortChannel"
		if strings.HasPrefix(*intf_lagId, lagPrefix) {
			result["aggregate-id"] = intf_lagId
		}
	}

	log.Infof("DbToYang_intf_eth_aggr_id_xfmr result %v", result)

	return result, err
}

func getIntfCountersTblKey(d *db.DB, ifKey string) (string, error) {
	var oid string

	portOidCountrTblTs := &db.TableSpec{Name: "COUNTERS_PORT_NAME_MAP"}
	ifCountInfo, err := d.GetMapAll(portOidCountrTblTs)
	if err != nil {
		log.Error("Port-OID (Counters) get for all the interfaces failed!")
		return oid, err
	}

	if ifCountInfo.IsPopulated() {
		_, ok := ifCountInfo.Field[ifKey]
		if !ok {
			err = errors.New("OID info not found from Counters DB for interface " + ifKey)
		} else {
			oid = ifCountInfo.Field[ifKey]
		}
	} else {
		err = errors.New("Get for OID info from all the interfaces from Counters DB failed!")
	}

	return oid, err
}

func getCounters(entry *db.Value, attr string, counter_val **uint64) error {

	var ok bool = false
	var err error
	val1, ok := entry.Field[attr]
	if !ok {
		return errors.New("Attr " + attr + "doesn't exist in IF table Map!")
	}

	if len(val1) > 0 {
		v, _ := strconv.ParseUint(val1, 10, 64)
		*counter_val = &v
		return nil
	}
	return err
}

var portCntList []string = []string{"in-octets", "in-unicast-pkts", "in-broadcast-pkts", "in-multicast-pkts",
	"in-errors", "in-discards", "in-pkts", "in-fcs-errors", "out-octets", "out-unicast-pkts",
	"out-broadcast-pkts", "out-multicast-pkts", "out-errors", "out-discards",
	"out-pkts"}
var etherCntList []string = []string{"in-oversize-frames", "in-undersize-frames", "in-jabber-frames", "in-fragment-frames", "in-distribution/in-frames-128-255-octets"}
var etherCntInList []string = []string{"in-frames-64-octets", "in-frames-65-127-octets", "in-frames-128-255-octets",
	"in-frames-256-511-octets", "in-frames-512-1023-octets", "in-frames-1024-1518-octets"}
var subV4CntList = []string{"in-pkts", "out-pkts"}
var subV6CntList = []string{"in-discarded-pkts", "out-discarded-pkts", "in-pkts", "out-pkts"}

func getSpecificCounterAttr(targetUriPath string, entry *db.Value, counter interface{}) (bool, error) {

	var e error
	var ok bool
	var counter_val *ocbinds.OpenconfigInterfaces_Interfaces_Interface_State_Counters
	var eth_counter_val *ocbinds.OpenconfigInterfaces_Interfaces_Interface_Ethernet_State_Counters
	var v4_sub_counter_val *ocbinds.OpenconfigInterfaces_Interfaces_Interface_Subinterfaces_Subinterface_Ipv4_State_Counters
	var v6_sub_counter_val *ocbinds.OpenconfigInterfaces_Interfaces_Interface_Subinterfaces_Subinterface_Ipv6_State_Counters

	switch {
	case strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/state/counters"):
		if counter_val, ok = counter.(*ocbinds.OpenconfigInterfaces_Interfaces_Interface_State_Counters); !ok {
			log.Infof(targetUriPath + " OpenconfigInterfaces_Interfaces_Interface_State_Counters is not valid")
			return true, nil
		}
	case strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv4/state/counters"),
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv4/state/counters"):
		if v4_sub_counter_val, ok = counter.(*ocbinds.OpenconfigInterfaces_Interfaces_Interface_Subinterfaces_Subinterface_Ipv4_State_Counters); !ok {
			log.Infof(targetUriPath + " OpenconfigInterfaces_Interfaces_Interface_Subinterfaces_Subinterface_Ipv4_State_Counters is not valid")
			return true, nil
		}
	case strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv6/state/counters"),
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv6/state/counters"):
		if v6_sub_counter_val, ok = counter.(*ocbinds.OpenconfigInterfaces_Interfaces_Interface_Subinterfaces_Subinterface_Ipv6_State_Counters); !ok {
			log.Infof(targetUriPath + " OpenconfigInterfaces_Interfaces_Interface_Subinterfaces_Subinterface_Ipv6_State_Counters")
			return true, nil
		}
	case strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/ethernet/state/counters"),
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/state/counters"):
		if eth_counter_val, ok = counter.(*ocbinds.OpenconfigInterfaces_Interfaces_Interface_Ethernet_State_Counters); !ok {
			log.Infof(targetUriPath + " OpenconfigInterfaces_Interfaces_Interface_Ethernet_State_Counters")
			return true, nil
		}
	default:
		log.Infof(targetUriPath + " - Not an valid interface counter paths")
		return true, nil
	}

	switch targetUriPath {
	case "/openconfig-interfaces:interfaces/interface/state/counters/in-octets":
		e = getCounters(entry, "SAI_PORT_STAT_IF_IN_OCTETS", &counter_val.InOctets)
		return true, e

	case "/openconfig-interfaces:interfaces/interface/state/counters/in-unicast-pkts":
		e = getCounters(entry, "SAI_PORT_STAT_IF_IN_UCAST_PKTS", &counter_val.InUnicastPkts)
		return true, e

	case "/openconfig-interfaces:interfaces/interface/state/counters/in-broadcast-pkts":
		e = getCounters(entry, "SAI_PORT_STAT_IF_IN_BROADCAST_PKTS", &counter_val.InBroadcastPkts)
		return true, e

	case "/openconfig-interfaces:interfaces/interface/state/counters/in-multicast-pkts":
		e = getCounters(entry, "SAI_PORT_STAT_IF_IN_MULTICAST_PKTS", &counter_val.InMulticastPkts)
		return true, e

	case "/openconfig-interfaces:interfaces/interface/state/counters/in-errors":
		e = getCounters(entry, "SAI_PORT_STAT_IF_IN_ERRORS", &counter_val.InErrors)
		return true, e

	case "/openconfig-interfaces:interfaces/interface/state/counters/in-discards":
		e = getCounters(entry, "SAI_PORT_STAT_IF_IN_DISCARDS", &counter_val.InDiscards)
		return true, e

	case "/openconfig-interfaces:interfaces/interface/state/counters/in-fcs-errors":
		e = getCounters(entry, "SAI_PORT_STAT_ETHER_STATS_CRC_ALIGN_ERRORS", &counter_val.InFcsErrors)
		return true, e

	case "/openconfig-interfaces:interfaces/interface/state/counters/in-pkts":
		var inNonUCastPkt, inUCastPkt *uint64
		var in_pkts uint64

		e = getCounters(entry, "SAI_PORT_STAT_IF_IN_NON_UCAST_PKTS", &inNonUCastPkt)
		if e == nil {
			e = getCounters(entry, "SAI_PORT_STAT_IF_IN_UCAST_PKTS", &inUCastPkt)
			if e != nil {
				return true, e
			}
			in_pkts = *inUCastPkt + *inNonUCastPkt
			counter_val.InPkts = &in_pkts
			return true, e
		} else {
			return true, e
		}

	case "/openconfig-interfaces:interfaces/interface/state/counters/out-octets":
		e = getCounters(entry, "SAI_PORT_STAT_IF_OUT_OCTETS", &counter_val.OutOctets)
		return true, e

	case "/openconfig-interfaces:interfaces/interface/state/counters/out-unicast-pkts":
		e = getCounters(entry, "SAI_PORT_STAT_IF_OUT_UCAST_PKTS", &counter_val.OutUnicastPkts)
		return true, e

	case "/openconfig-interfaces:interfaces/interface/state/counters/out-broadcast-pkts":
		e = getCounters(entry, "SAI_PORT_STAT_IF_OUT_BROADCAST_PKTS", &counter_val.OutBroadcastPkts)
		return true, e

	case "/openconfig-interfaces:interfaces/interface/state/counters/out-multicast-pkts":
		e = getCounters(entry, "SAI_PORT_STAT_IF_OUT_MULTICAST_PKTS", &counter_val.OutMulticastPkts)
		return true, e

	case "/openconfig-interfaces:interfaces/interface/state/counters/out-errors":
		e = getCounters(entry, "SAI_PORT_STAT_IF_OUT_ERRORS", &counter_val.OutErrors)
		return true, e

	case "/openconfig-interfaces:interfaces/interface/state/counters/out-discards":
		e = getCounters(entry, "SAI_PORT_STAT_IF_OUT_DISCARDS", &counter_val.OutDiscards)
		return true, e

	case "/openconfig-interfaces:interfaces/interface/state/counters/out-pkts":
		var outNonUCastPkt, outUCastPkt *uint64
		var out_pkts uint64

		e = getCounters(entry, "SAI_PORT_STAT_IF_OUT_NON_UCAST_PKTS", &outNonUCastPkt)
		if e == nil {
			e = getCounters(entry, "SAI_PORT_STAT_IF_OUT_UCAST_PKTS", &outUCastPkt)
			if e != nil {
				return true, e
			}
			out_pkts = *outUCastPkt + *outNonUCastPkt
			counter_val.OutPkts = &out_pkts
			return true, e
		} else {
			return true, e
		}

	case "/openconfig-interfaces:interfaces/interface/ethernet/state/counters/in-oversize-frames",
		"/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/state/counters/in-oversize-frames":
		e = getCounters(entry, "SAI_PORT_STAT_ETHER_RX_OVERSIZE_PKTS", &eth_counter_val.InOversizeFrames)
		return true, e
	case "/openconfig-interfaces:interfaces/interface/ethernet/state/counters/in-undersize-frames",
		"/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/state/counters/in-undersize-frames":
		e = getCounters(entry, "SAI_PORT_STAT_ETHER_STATS_UNDERSIZE_PKTS", &eth_counter_val.InUndersizeFrames)
		return true, e
	case "/openconfig-interfaces:interfaces/interface/ethernet/state/counters/in-jabber-frames",
		"/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/state/counters/in-jabber-frames":
		e = getCounters(entry, "SAI_PORT_STAT_ETHER_STATS_JABBERS", &eth_counter_val.InJabberFrames)
		return true, e
	case "/openconfig-interfaces:interfaces/interface/ethernet/state/counters/in-fragment-frames",
		"/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/state/counters/in-fragment-frames":
		e = getCounters(entry, "SAI_PORT_STAT_ETHER_STATS_FRAGMENTS", &eth_counter_val.InFragmentFrames)
		return true, e
	case "/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/state/counters/openconfig-if-ethernet-ext:in-distribution/in-frames-64-octets":
		ygot.BuildEmptyTree(eth_counter_val)
		e = getCounters(entry, "SAI_PORT_STAT_ETHER_IN_PKTS_64_OCTETS", &eth_counter_val.InDistribution.InFrames_64Octets)
		return true, e
	case "/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/state/counters/openconfig-if-ethernet-ext:in-distribution/in-frames-65-127-octets":
		ygot.BuildEmptyTree(eth_counter_val)
		e = getCounters(entry, "SAI_PORT_STAT_ETHER_IN_PKTS_65_TO_127_OCTETS", &eth_counter_val.InDistribution.InFrames_65_127Octets)
		return true, e
	case "/openconfig-interfaces:interfaces/interface/ethernet/state/counters/openconfig-if-ethernet-ext:in-distribution/in-frames-128-255-octets",
		"/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/state/counters/openconfig-if-ethernet-ext:in-distribution/in-frames-128-255-octets":
		ygot.BuildEmptyTree(eth_counter_val)
		e = getCounters(entry, "SAI_PORT_STAT_ETHER_IN_PKTS_128_TO_255_OCTETS", &eth_counter_val.InDistribution.InFrames_128_255Octets)
		return true, e
	case "/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/state/counters/openconfig-if-ethernet-ext:in-distribution/in-frames-256-511-octets":
		ygot.BuildEmptyTree(eth_counter_val)
		e = getCounters(entry, "SAI_PORT_STAT_ETHER_IN_PKTS_256_TO_511_OCTETS", &eth_counter_val.InDistribution.InFrames_256_511Octets)
		return true, e
	case "/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/state/counters/openconfig-if-ethernet-ext:in-distribution/in-frames-512-1023-octets":
		ygot.BuildEmptyTree(eth_counter_val)
		e = getCounters(entry, "SAI_PORT_STAT_ETHER_IN_PKTS_512_TO_1023_OCTETS", &eth_counter_val.InDistribution.InFrames_512_1023Octets)
		return true, e
	case "/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/state/counters/openconfig-if-ethernet-ext:in-distribution/in-frames-1024-1518-octets":
		ygot.BuildEmptyTree(eth_counter_val)
		e = getCounters(entry, "SAI_PORT_STAT_ETHER_IN_PKTS_1024_TO_1518_OCTETS", &eth_counter_val.InDistribution.InFrames_1024_1518Octets)
		return true, e
	case "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv4/state/counters/out-pkts",
		"/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv4/state/counters/out-pkts":
		var outNonUCastPkt, outUCastPkt *uint64
		ygot.BuildEmptyTree(v4_sub_counter_val)
		if e = getCounters(entry, "SAI_PORT_STAT_IP_OUT_NON_UCAST_PKTS", &outNonUCastPkt); e != nil {
			return true, e
		}
		if e = getCounters(entry, "SAI_PORT_STAT_IP_OUT_UCAST_PKTS", &outUCastPkt); e != nil {
			return true, e
		}
		out_pkts := *outUCastPkt + *outNonUCastPkt
		v4_sub_counter_val.OutPkts = &out_pkts
		return true, nil
	case "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv4/state/counters/in-pkts",
		"/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv4/state/counters/in-pkts":
		ygot.BuildEmptyTree(v4_sub_counter_val)
		e = getCounters(entry, "SAI_PORT_STAT_IP_IN_RECEIVES", &v4_sub_counter_val.InPkts)
		return true, e
	case "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv6/state/counters/out-pkts",
		"/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv6/state/counters/out-pkts":
		var outNonUCastPkt, outUCastPkt *uint64

		ygot.BuildEmptyTree(v6_sub_counter_val)
		if e = getCounters(entry, "SAI_PORT_STAT_IPV6_OUT_NON_UCAST_PKTS", &outNonUCastPkt); e != nil {
			return true, e
		}
		if e = getCounters(entry, "SAI_PORT_STAT_IPV6_OUT_UCAST_PKTS", &outUCastPkt); e != nil {
			return true, e
		}
		out_pkts := *outUCastPkt + *outNonUCastPkt
		v6_sub_counter_val.OutPkts = &out_pkts
		return true, nil
	case "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv6/state/counters/in-pkts",
		"/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv6/state/counters/in-pkts":
		ygot.BuildEmptyTree(v6_sub_counter_val)
		e = getCounters(entry, "SAI_PORT_STAT_IPV6_IN_RECEIVES", &v6_sub_counter_val.InPkts)
		return true, e
	case "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv6/state/counters/in-discarded-pkts",
		"/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv6/state/counters/in-discarded-pkts":
		ygot.BuildEmptyTree(v6_sub_counter_val)
		e = getCounters(entry, "SAI_PORT_STAT_IPV6_IN_DISCARDS", &v6_sub_counter_val.InDiscardedPkts)
		return true, e
	case "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv6/state/counters/out-discarded-pkts",
		"/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv6/state/counters/out-discarded-pkts":
		ygot.BuildEmptyTree(v6_sub_counter_val)
		e = getCounters(entry, "SAI_PORT_STAT_IPV6_OUT_DISCARDS", &v6_sub_counter_val.OutDiscardedPkts)
		return true, e

	default:
		log.Infof(targetUriPath + " - Not an interface state counter attribute")
	}
	return false, nil
}

var DbToYang_intf_get_counters_xfmr SubTreeXfmrDbToYang = func(inParams XfmrParams) error {
	var err error

	intfsObj := getIntfsRoot(inParams.ygRoot)
	pathInfo := NewPathInfo(inParams.uri)
	uriIfName := pathInfo.Var("name")
	ifName := uriIfName

	targetUriPath := pathInfo.YangPath
	log.Info("targetUriPath is ", targetUriPath)

	if !strings.Contains(targetUriPath, "/openconfig-interfaces:interfaces/interface/state/counters") {
		log.Infof("%s is redundant", targetUriPath)
		return err
	}

	intfType, _, ierr := getIntfTypeByName(ifName)
	if intfType == IntfTypeUnset || ierr != nil {
		log.Info("DbToYang_intf_get_counters_xfmr - Invalid interface type IntfTypeUnset")
		return errors.New("Invalid interface type IntfTypeUnset")
	}
	intTbl := IntfTypeTblMap[intfType]
	if intTbl.CountersHdl.PopulateCounters == nil {
		log.Infof("Counters for Interface: %s not supported!", ifName)
		return nil
	}
	var state_counters *ocbinds.OpenconfigInterfaces_Interfaces_Interface_State_Counters

	if intfsObj != nil && intfsObj.Interface != nil && len(intfsObj.Interface) > 0 {
		var ok bool = false
		var intfObj *ocbinds.OpenconfigInterfaces_Interfaces_Interface
		if intfObj, ok = intfsObj.Interface[uriIfName]; !ok {
			intfObj, _ = intfsObj.NewInterface(uriIfName)
			ygot.BuildEmptyTree(intfObj)
		}
		ygot.BuildEmptyTree(intfObj)
		if intfObj.State == nil || intfObj.State.Counters == nil {
			ygot.BuildEmptyTree(intfObj.State)
		}
		state_counters = intfObj.State.Counters
	} else {
		ygot.BuildEmptyTree(intfsObj)
		intfObj, _ := intfsObj.NewInterface(uriIfName)
		ygot.BuildEmptyTree(intfObj)
		state_counters = intfObj.State.Counters
	}

	err = intTbl.CountersHdl.PopulateCounters(inParams, "", state_counters)
	if log.V(3) {
		log.Info("DbToYang_intf_get_counters_xfmr - ", state_counters)
	}

	return err
}

var Subscribe_intf_get_counters_xfmr SubTreeXfmrSubscribe = func(inParams XfmrSubscInParams) (XfmrSubscOutParams, error) {
	var err error
	var result XfmrSubscOutParams

	if inParams.subscProc == TRANSLATE_SUBSCRIBE {
		log.Info("Subscribe_intf_get_counters_xfmr: inParams.subscProc: ", inParams.subscProc)

		pathInfo := NewPathInfo(inParams.uri)
		targetUriPath := pathInfo.YangPath

		log.Infof("Subscribe_intf_get_counters_xfmr:- URI:%s pathinfo:%s ", inParams.uri, pathInfo.Path)
		log.Infof("Subscribe_intf_get_counters_xfmr:- Target URI path:%s", targetUriPath)

		// to handle the TRANSLATE_SUBSCRIBE
		result.nOpts = new(notificationOpts)
		result.nOpts.pType = Sample
		result.nOpts.mInterval = 30
		result.isVirtualTbl = false
		result.needCache = true
		result.dbDataMap = make(RedisDbSubscribeMap)

		ifName := pathInfo.Var("name")
		log.Info("Subscribe_intf_get_counters_xfmr: ifName: ", ifName)

		if ifName == "" || ifName == "*" {
			if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/state/counters") {
				ifName = "Eth" + "*"
				tblName, err := getPortTableNameByDBId(IntfTypeTblMap[IntfTypeEthernet], db.ConfigDB)
				if err != nil {
					return result, errors.New("Subscribe_intf_get_counters_xfmr table name not found. Err: " + err.Error())
				}

				result.dbDataMap = RedisDbSubscribeMap{db.ConfigDB: {tblName: {ifName: {}}}}
			} else {
				ifName = "*"
				result.dbDataMap[db.ConfigDB] = make(map[string]map[string]map[string]string)
				for _, tblName := range dbIdToTblMap[db.ConfigDB] {
					result.dbDataMap[db.ConfigDB][tblName] = map[string]map[string]string{ifName: {}}
				}
			}
		} else {
			intfType, _, ierr := getIntfTypeByName(ifName)
			if intfType == IntfTypeUnset || ierr != nil {
				return result, tlerr.InvalidArgsError{Format: "Invalid interface: " + ifName}
			}
			tblName, err := getPortTableNameByDBId(IntfTypeTblMap[intfType], db.ConfigDB)
			if err != nil {
				return result, errors.New("Subscribe_intf_get_counters_xfmr table name not found. Err: " + err.Error())
			}

			result.dbDataMap = RedisDbSubscribeMap{db.ConfigDB: {tblName: {ifName: {}}}}
		}

		log.Info("Subscribe_intf_get_counters_xfmr: result ", result)
	}
	return result, err
}

var DbToYangPath_intf_get_counters_path_xfmr PathXfmrDbToYangFunc = func(params XfmrDbToYgPathParams) error {
	log.Info("DbToYangPath_intf_get_counters_path_xfmr: params: ", params)

	intfRoot := "/openconfig-interfaces:interfaces/interface"

	if params.tblName != "COUNTERS_PORT_NAME_MAP" {
		log.Info("DbToYangPath_intf_get_counters_path_xfmr: from wrong table: ", params.tblName)
		return nil
	}

	if (params.tblName == "COUNTERS_PORT_NAME_MAP") && (len(params.tblKeyComp) > 0) {
		params.ygPathKeys[intfRoot+"/name"] = params.tblKeyComp[0]
	} else {
		log.Info("DbToYangPath_intf_get_counters_path_xfmr, wrong param: tbl ", params.tblName, " key ", params.tblKeyComp)
		return nil
	}

	log.Info("DbToYangPath_intf_get_counters_path_xfmr: params.ygPathkeys: ", params.ygPathKeys)

	return nil
}

var Subscribe_intf_get_ether_counters_xfmr SubTreeXfmrSubscribe = func(inParams XfmrSubscInParams) (XfmrSubscOutParams, error) {
	return Subscribe_intf_get_counters_xfmr(inParams)
}

var populatePortCounters PopulateIntfCounters = func(inParams XfmrParams, ifName string, counter interface{}) error {
	var err error
	pathInfo := NewPathInfo(inParams.uri)
	if ifName == "" {
		ifName = pathInfo.Var("name")
	}

	targetUriPath := pathInfo.YangPath

	if log.V(3) {
		log.Info("PopulateIntfCounters : inParams.curDb : ", inParams.curDb, "D: ", inParams.d, "DB index : ", inParams.dbs[inParams.curDb])
	}
	oid, oiderr := getIntfCountersTblKey(inParams.dbs[inParams.curDb], ifName)
	if oiderr != nil {
		log.Info(oiderr)
		return oiderr
	}
	cntTs := &db.TableSpec{Name: "COUNTERS"}
	entry, dbErr := inParams.dbs[inParams.curDb].GetEntry(cntTs, db.Key{Comp: []string{oid}})
	if dbErr != nil {
		log.Info("PopulateIntfCounters : not able find the oid entry in DB Counters table")
		return dbErr
	}
	CounterData := entry

	switch targetUriPath {
	case "/openconfig-interfaces:interfaces/interface/state/counters":
		for _, attr := range portCntList {
			uri := targetUriPath + "/" + attr
			if ok, err := getSpecificCounterAttr(uri, &CounterData, counter); !ok || err != nil {
				log.Info("Get Counter URI failed :", uri)
				//err = errors.New("Get Counter URI failed")
			}
		}
	case "/openconfig-interfaces:interfaces/interface/ethernet/state/counters",
		"/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/state/counters":
		for _, attr := range etherCntList {
			uri := targetUriPath + "/" + attr
			if ok, err := getSpecificCounterAttr(uri, &CounterData, counter); !ok || err != nil {
				log.Info("Get Ethernet Counter URI failed :", uri)
				//err = errors.New("Get Ethernet Counter URI failed")
			}
		}
		targetUriPath = "/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/state/counters/openconfig-if-ethernet-ext:in-distribution"
		fallthrough
	case "/openconfig-interfaces:interfaces/interface/ethernet/state/counters/openconfig-if-ethernet-ext:in-distribution",
		"/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/state/counters/openconfig-if-ethernet-ext:in-distribution":
		for _, attr := range etherCntInList {
			uri := targetUriPath + "/" + attr
			if ok, err := getSpecificCounterAttr(uri, &CounterData, counter); !ok || err != nil {
				log.Info("Get Ethernet Counter URI failed :", uri)
			}
		}
	case "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv4/state/counters",
		"/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv4/state/counters":
		for _, attr := range subV4CntList {
			uri := targetUriPath + "/" + attr
			if ok, err := getSpecificCounterAttr(uri, &CounterData, counter); !ok || err != nil {
				log.Info("Get subinterface IPv4 Counter URI failed :", uri)
			}
		}
	case "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv6/state/counters",
		"/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv6/state/counters":
		for _, attr := range subV6CntList {
			uri := targetUriPath + "/" + attr
			if ok, err := getSpecificCounterAttr(uri, &CounterData, counter); !ok || err != nil {
				log.Info("Get subinterface IPv6 Counter URI failed :", uri)
			}
		}
	default:
		_, err = getSpecificCounterAttr(targetUriPath, &CounterData, counter)
	}

	return err
}

var YangToDb_intf_counters_key KeyXfmrYangToDb = func(inParams XfmrParams) (string, error) {
	pathInfo := NewPathInfo(inParams.uri)
	intfName := pathInfo.Var("name")
	oid, oiderr := getIntfCountersTblKey(inParams.dbs[inParams.curDb], intfName)

	return oid, oiderr
}

var DbToYang_intf_counters_key KeyXfmrDbToYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	rmap := make(map[string]interface{})
	var err error
	return rmap, err
}

var DbToYang_intf_get_ether_counters_xfmr SubTreeXfmrDbToYang = func(inParams XfmrParams) error {
	var err error

	intfsObj := getIntfsRoot(inParams.ygRoot)
	pathInfo := NewPathInfo(inParams.uri)
	uriIfName := pathInfo.Var("name")
	ifName := uriIfName
	log.Info("Ether counters subtree and ifname: ", ifName)

	targetUriPath := pathInfo.YangPath
	intfType, _, ierr := getIntfTypeByName(ifName)
	if intfType == IntfTypeUnset || ierr != nil {
		log.Info("DbToYang_intf_get_ether_counters_xfmr - Invalid interface type IntfTypeUnset")
		return errors.New("Invalid interface type IntfTypeUnset")
	}
	if intfType == IntfTypeCpu {
		log.Infof("DbToYang_intf_get_ether_counters_xfmr - Ether Stats not supported for intfType %v", intfType)
		return errors.New("Ethernet counters not supported.")
	}

	if !strings.Contains(targetUriPath, "/openconfig-interfaces:interfaces/interface/ethernet/state/counters") &&
		!strings.Contains(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-if-ethernet:ethernet/state/counters") {
		log.Infof("%s is redundant", targetUriPath)
		return err
	}

	var intfObj *ocbinds.OpenconfigInterfaces_Interfaces_Interface
	var eth_counters *ocbinds.OpenconfigInterfaces_Interfaces_Interface_Ethernet_State_Counters

	if intfsObj != nil && intfsObj.Interface != nil && len(intfsObj.Interface) > 0 {
		var ok bool = false
		if intfObj, ok = intfsObj.Interface[uriIfName]; !ok {
			intfObj, _ = intfsObj.NewInterface(uriIfName)
		}
		ygot.BuildEmptyTree(intfObj)
	} else {
		ygot.BuildEmptyTree(intfsObj)
		intfObj, _ = intfsObj.NewInterface(uriIfName)
		ygot.BuildEmptyTree(intfObj)
	}

	ygot.BuildEmptyTree(intfObj.Ethernet)
	ygot.BuildEmptyTree(intfObj.Ethernet.State)
	ygot.BuildEmptyTree(intfObj.Ethernet.State.Counters)
	eth_counters = intfObj.Ethernet.State.Counters

	return populatePortCounters(inParams, "", eth_counters)
}

var intf_post_xfmr PostXfmrFunc = func(inParams XfmrParams) error {

	requestUriPath := (NewPathInfo(inParams.requestUri)).YangPath
	log.Info("Entering intf_post_xfmr")
	log.Info(requestUriPath)
	xpath, _, _ := XfmrRemoveXPATHPredicates(inParams.requestUri)

	if inParams.oper == DELETE {

		err_str := "Delete not allowed at this container"
		/* Preventing delete at IPv6 config level*/
		if xpath == "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv6/config" {
			log.Info("In interface Post transformer for DELETE op ==> URI : ", inParams.requestUri)
			return tlerr.NotSupported(err_str)
		}

		/* For delete request and for fields with default value, transformer adds subOp map with update operation (to update with default value).
		   So, adding code to clear the update SubOp map for delete operation to go through for the following requestUriPath */
		if xpath == "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv6/config/enabled" ||
			xpath == "/openconfig-interfaces:interfaces/interface/routed-vlan/ipv6/config/enabled" {
			if len(inParams.subOpDataMap) > 0 {
				dbMap := make(map[string]map[string]db.Value)
				if inParams.subOpDataMap[UPDATE] != nil && (*inParams.subOpDataMap[UPDATE])[db.ConfigDB] != nil {
					(*inParams.subOpDataMap[UPDATE])[db.ConfigDB] = dbMap
				}
				log.Info("intf_post_xfmr inParams.subOpDataMap :", inParams.subOpDataMap)
			}
		}
	} else if inParams.oper == UPDATE {
		if replace, ok := inParams.subOpDataMap[REPLACE]; ok {
			if (*replace)[db.ConfigDB] != nil {
				if portTable, ok := (*replace)[db.ConfigDB]["PORT"]; ok {
					for key := range portTable {
						delete(inParams.yangDefValMap["PORT"], key)
					}
				}
			}
		}
	}
	return nil
}

var intf_pre_xfmr PreXfmrFunc = func(inParams XfmrParams) error {
	var err error
	if inParams.oper == DELETE || inParams.oper == REPLACE {
		requestUriPath := (NewPathInfo(inParams.requestUri)).YangPath
		if log.V(3) {
			log.Info("intf_pre_xfmr:- Request URI path = ", requestUriPath)
		}
		errStr := "Delete operation not supported for this path - "
		if inParams.oper == REPLACE {
			errStr = "Replace operation not supported for this path - "
		}
		switch requestUriPath {
		case "/openconfig-interfaces:interfaces":
			errStr += requestUriPath
			return tlerr.InvalidArgsError{Format: errStr}
		case "/openconfig-interfaces:interfaces/interface":
			pathInfo := NewPathInfo(inParams.uri)
			if len(pathInfo.Vars) == 0 {
				errStr += requestUriPath
				return tlerr.InvalidArgsError{Format: errStr}
			}
		}
	}
	return err
}

var intf_subintfs_table_xfmr TableXfmrFunc = func(inParams XfmrParams) ([]string, error) {
	var tblList []string

	pathInfo := NewPathInfo(inParams.uri)
	ifName := pathInfo.Var("name")
	idx := pathInfo.Var("index")

	if inParams.oper == SUBSCRIBE {
		var _intfTypeList []E_InterfaceType

		if idx != "*" && idx != "0" {
			err_str := "Subinterfaces not supported"
			return tblList, tlerr.NotSupported(err_str)
		}

		if ifName == "*" {
			_intfTypeList = append(_intfTypeList, IntfTypeEthernet)
		} else {
			_ifType, _, _err := getIntfTypeByName(ifName)
			if _ifType == IntfTypeUnset || _err != nil {
				return tblList, errors.New("Invalid interface type IntfTypeUnset")
			}
			_intfTypeList = append(_intfTypeList, _ifType)
		}

		for _, _ifType := range _intfTypeList {
			_intfTblName, _ := getIntfTableNameByDBId(IntfTypeTblMap[_ifType], inParams.curDb)
			tblList = append(tblList, _intfTblName)
		}

		log.V(3).Info("intf_subintfs_table_xfmr: URI: ", inParams.uri, " OP:", inParams.oper, " ifName:", ifName, " idx:", idx, " tblList:", tblList)
		return tblList, nil
	}

	log.Info("intf_subintfs_table_xfmr: URI: ", inParams.uri)

	if idx == "" {
		if inParams.oper == GET || inParams.oper == DELETE {
			if inParams.dbDataMap != nil {
				(*inParams.dbDataMap)[db.ConfigDB]["SUBINTF_TBL"] = make(map[string]db.Value)
				(*inParams.dbDataMap)[db.ConfigDB]["SUBINTF_TBL"]["0"] = db.Value{Field: make(map[string]string)}
				tblList = append(tblList, "SUBINTF_TBL")
			}
		}
		log.Info("intf_subintfs_table_xfmr - Subinterface get operation ")
	} else {
		if idx == "0" {
			if inParams.dbDataMap != nil {
				(*inParams.dbDataMap)[db.ConfigDB]["SUBINTF_TBL"] = make(map[string]db.Value)
				(*inParams.dbDataMap)[db.ConfigDB]["SUBINTF_TBL"]["0"] = db.Value{Field: make(map[string]string)}
				(*inParams.dbDataMap)[db.ConfigDB]["SUBINTF_TBL"]["0"].Field["NULL"] = "NULL"
			}
			tblList = append(tblList, "SUBINTF_TBL")
		} else if idx != "0" {
			err_str := "Subinterfaces not supported"
			return tblList, tlerr.NotSupported(err_str)
		}
		if log.V(3) {
			log.Info("intf_subintfs_table_xfmr - Subinterface get operation ")
		}
	}

	return tblList, nil
}

var YangToDb_intf_subintfs_xfmr KeyXfmrYangToDb = func(inParams XfmrParams) (string, error) {
	var subintf_key string
	var err error

	log.Info("YangToDb_intf_subintfs_xfmr - inParams.uri ", inParams.uri)

	pathInfo := NewPathInfo(inParams.uri)
	ifName := pathInfo.Var("name")
	if ifName == "*" {
		return ifName, nil
	}

	intfType, _, ierr := getIntfTypeByName(ifName)
	if intfType == IntfTypeUnset || ierr != nil {
		return ifName, errors.New("Invalid interface type IntfTypeUnset")
	}

	idx := pathInfo.Var("index")

	if idx != "0" && idx != "*" && idx != "" {
		err_str := "Subinterfaces not supported"
		return subintf_key, tlerr.NotSupported(err_str)
	} else if inParams.oper == SUBSCRIBE && idx == "0" {
		subintf_key = ifName
	} else { /* For get 0 index case & subscribe index * case */
		subintf_key = idx
	}

	log.Info("YangToDb_intf_subintfs_xfmr - return subintf_key ", subintf_key)
	return subintf_key, err
}

var DbToYang_intf_subintfs_xfmr KeyXfmrDbToYang = func(inParams XfmrParams) (map[string]interface{}, error) {

	if log.V(3) {
		log.Info("Entering DbToYang_intf_subintfs_xfmr")
	}
	var idx string

	idx = inParams.key
	var i32 uint32
	i32 = 0

	rmap := make(map[string]interface{})
	var err error
	i64, _ := strconv.ParseUint(idx, 10, 32)
	i32 = uint32(i64)
	if i32 != 0 {
		log.Info("DbToYang_intf_subintfs_xfmr - rmap ", rmap)
		err_str := "Subinterfaces not supported"
		return rmap, tlerr.NotSupported(err_str)
	}
	rmap["index"] = i64
	log.Info("DbToYang_intf_subintfs_xfmr rmap ", rmap)
	return rmap, err
}

var YangToDb_subintf_ip_addr_key_xfmr KeyXfmrYangToDb = func(inParams XfmrParams) (string, error) {
	if log.V(3) {
		log.Info("Entering YangToDb_subintf_ip_addr_key_xfmr")
	}
	var err error
	var inst_key string
	pathInfo := NewPathInfo(inParams.uri)
	inst_key = pathInfo.Var("ip")
	log.Infof("URI:%v Interface IP:%v", inParams.uri, inst_key)
	return inst_key, err
}
var DbToYang_subintf_ip_addr_key_xfmr KeyXfmrDbToYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	if log.V(3) {
		log.Info("Entering DbToYang_subintf_ip_addr_key_xfmr")
	}
	rmap := make(map[string]interface{})
	return rmap, nil
}

var YangToDb_subif_index_xfmr FieldXfmrYangToDb = func(inParams XfmrParams) (map[string]string, error) {
	res_map := make(map[string]string)
	var err error

	pathInfo := NewPathInfo(inParams.uri)
	uriIfName := pathInfo.Var("name")
	log.Info(uriIfName)
	ifName := uriIfName

	res_map["parent"] = ifName

	log.Info("YangToDb_subif_index_xfmr: res_map:", res_map)
	return res_map, err
}

var DbToYang_subif_index_xfmr FieldXfmrDbtoYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	res_map := make(map[string]interface{})

	pathInfo := NewPathInfo(inParams.uri)
	id := pathInfo.Var("index")
	log.Info("DbToYang_subif_index_xfmr: Sub-interface Index = ", id)
	i64, _ := strconv.ParseUint(id, 10, 32)
	i32 := uint32(i64)
	if i32 != 0 {
		err_str := "Subinterfaces not supported"
		return res_map, tlerr.NotSupported(err_str)
	}
	res_map["index"] = i64
	return res_map, nil
}

/* Get interface to IP mapping for all interfaces in the given table */
func getCachedAllIntfIpMap(dbCl *db.DB, tblName string, ipv4 bool, ipv6 bool, ip string, tblPattern *db.Table) (map[string]map[string]db.Value, error) {
	var err error
	all := true
	intfIpMap := make(map[string]map[string]db.Value)
	if !ipv4 || !ipv6 {
		all = false
	}
	log.V(3).Info("Inside getCachedAllIntfIpMap: Get Interface IP Info from table cache to Internal DS")

	//Get keys from tblPattern
	keys, err := tblPattern.GetKeys()
	if err != nil {
		return intfIpMap, err
	}

	for _, key := range keys {
		ifName := key.Get(0)
		intfType, _, ierr := getIntfTypeByName(ifName)
		if intfType == IntfTypeUnset || ierr != nil {
			continue
		}

		if !all {
			ipB, _, _ := parseCIDR(key.Get(1))
			if (validIPv4(ipB.String()) && (!ipv4)) ||
				(validIPv6(ipB.String()) && (!ipv6)) {
				continue
			}
			if ip != "" {
				ipStr, _ := getNormalizedIpStr(ip)
				if ipB.String() != ipStr {
					continue
				}
			}
		}

		ipInfo, _ := tblPattern.GetEntry(db.Key{Comp: []string{ifName, key.Get(1)}})

		if _, ok := intfIpMap[ifName]; !ok {
			intfIpMap[ifName] = make(map[string]db.Value)
		}

		intfIpMap[ifName][key.Get(1)] = ipInfo
	}
	return intfIpMap, err
}

/* Handle IP get & populate ip addresses ygot tree for all vlan interfaces */
func handleAllVlanIntfIPGet(inParams XfmrParams) error {
	var err error
	intfsObj := getIntfsRoot(inParams.ygRoot)

	var cfgTblPattern db.Table
	var appTblPattern db.Table
	// Get all entries with keys from VLAN_INTERFACE(ConfigDB) table matching specified pattern.
	d1 := inParams.dbs[db.ConfigDB]
	tsc := db.TableSpec{Name: VLAN_INTERFACE_TN, CompCt: 2}
	keyPattern := db.Key{Comp: []string{"*", "*"}}
	cfgTblPattern, err = d1.GetTablePattern(&tsc, keyPattern) //Key Pattern: VLAN_INTERFACE|*|*
	if err != nil {
		log.Warning("handleAllVlanIntfIPGet: GetTablePattern() returns err:  ", err)
		return nil
	}
	// Get all entries with keys from INTF_TABLE(AppDB) table matching specified pattern.
	d2 := inParams.dbs[db.ApplDB]
	tsa := db.TableSpec{Name: INTF_TABLE_TN, CompCt: 2}
	keyPattern = db.Key{Comp: []string{"Vlan*", "*"}}
	appTblPattern, err = d2.GetTablePattern(&tsa, keyPattern) //Key Pattern: INTF_TABLE:Vlan*:*
	if err != nil {
		log.Warning("handleAllVlanIntfIPGet: GetTablePattern() returns err: ", err)
		return nil
	}

	//Get interface to ip mapping for all vlan interfaces in cfgTblPattern
	intfIpMapCfgDB, err := getCachedAllIntfIpMap(inParams.dbs[db.ConfigDB], VLAN_INTERFACE_TN, true, true, "", &cfgTblPattern)
	if err != nil {
		log.Warning("Get interface to ip mapping returned error: ", err)
		return nil
	}
	if log.V(3) {
		log.Info("handleAllVlanIntfIPGet: all VLAN interfaces config ipMap - : ", intfIpMapCfgDB)
	}

	//Get interface to ip mapping for all vlan interfaces in appTblPattern
	intfIpMapAppDB, err := getCachedAllIntfIpMap(inParams.dbs[db.ApplDB], INTF_TABLE_TN, true, true, "", &appTblPattern)
	if err != nil {
		log.Warning("Get interface to ip mapping returned error: ", err)
		return nil
	}
	if log.V(3) {
		log.Info("handleAllVlanIntfIPGet: all VLAN interfaces: state ipMap - : ", intfIpMapAppDB)
	}

	if len(intfIpMapCfgDB) == 0 && len(intfIpMapAppDB) == 0 {
		// No IP config on any VLAN interface
		return nil
	}

	// YGOT filling for all vlan interfaces
	for vlanName, ipMapConfigDB := range intfIpMapCfgDB {
		intfObj := getIntfRoutedVlanObject(intfsObj, vlanName)
		convertRoutedVlanIpMapToOC(ipMapConfigDB, intfObj, false, "")
	}
	for vlanName, ipMapAppDB := range intfIpMapAppDB {
		intfObj := getIntfRoutedVlanObject(intfsObj, vlanName)
		convertRoutedVlanIpMapToOC(ipMapAppDB, intfObj, true, "")
	}

	return nil
}

func getIntfRoutedVlanObject(intfsObj *ocbinds.OpenconfigInterfaces_Interfaces, vlanName string) *ocbinds.OpenconfigInterfaces_Interfaces_Interface {
	var intfObj *ocbinds.OpenconfigInterfaces_Interfaces_Interface

	if intfsObj != nil && intfsObj.Interface != nil && len(intfsObj.Interface) > 0 {
		var ok bool = false
		if intfObj, ok = intfsObj.Interface[vlanName]; !ok {
			intfObj, _ = intfsObj.NewInterface(vlanName)
		}
		ygot.BuildEmptyTree(intfObj)
		if intfObj.RoutedVlan == nil {
			ygot.BuildEmptyTree(intfObj.RoutedVlan)
		}
	} else {
		ygot.BuildEmptyTree(intfsObj)
		intfObj, _ = intfsObj.NewInterface(vlanName)
		ygot.BuildEmptyTree(intfObj)
	}
	return intfObj
}

func handleAllIntfIPGetForTable(inParams XfmrParams, tblName string, isAppDb bool) error {
	var err error
	intfsObj := getIntfsRoot(inParams.ygRoot)
	var intfObj *ocbinds.OpenconfigInterfaces_Interfaces_Interface

	var tblPattern db.Table

	currDb := inParams.dbs[db.ConfigDB]
	if isAppDb {
		currDb = inParams.dbs[db.ApplDB]
	}

	dbTbl := db.TableSpec{Name: tblName, CompCt: 2}
	keyPattern := db.Key{Comp: []string{"*", "*"}}
	tblPattern, err = currDb.GetTablePattern(&dbTbl, keyPattern)

	if err != nil {
		log.Error("handleAllIntfIPGetForTable: GetTablePattern() returns err: %v", err)
		return nil
	}

	var intfIpMap map[string]map[string]db.Value
	if isAppDb {
		intfIpMap, err = getCachedAllIntfIpMap(inParams.dbs[db.ApplDB], tblName, true, true, "", &tblPattern)
	} else {
		intfIpMap, err = getCachedAllIntfIpMap(inParams.dbs[db.ConfigDB], tblName, true, true, "", &tblPattern)
	}

	if log.V(3) {
		log.Infof("handleAllIntfIPGetForTable, tbl: %v, intfIpMap: %v", tblName, intfIpMap)
	}

	if len(intfIpMap) == 0 {
		return nil
	}

	i32 := uint32(0)

	// YGOT filling
	for intfName, ipMapDB := range intfIpMap {
		if strings.HasPrefix(intfName, "Vlan") {
			continue
		}

		var name string
		name = *(&intfName)

		if intfsObj != nil && intfsObj.Interface != nil && len(intfsObj.Interface) > 0 {
			var ok bool = false
			if intfObj, ok = intfsObj.Interface[name]; !ok {
				intfObj, _ = intfsObj.NewInterface(name)
			}
			ygot.BuildEmptyTree(intfObj)
			if intfObj.Subinterfaces == nil {
				ygot.BuildEmptyTree(intfObj.Subinterfaces)
			}
		} else {
			ygot.BuildEmptyTree(intfsObj)
			intfObj, _ = intfsObj.NewInterface(name)
			ygot.BuildEmptyTree(intfObj)
		}

		if log.V(3) {
			log.Infof("handleAllIntfIPGetForTable, intfName: %v, name: %v, subidx: %v, ipmap: %v", intfName, name, i32, ipMapDB)
		}

		if isAppDb {
			convertIpMapToOC(ipMapDB, intfObj, true, i32)
		} else {
			convertIpMapToOC(ipMapDB, intfObj, false, i32)
		}
	}
	return nil
}

// ValidateIntfProvisionedForRelay helper function to validate IP address deletion if DHCP relay is provisioned
func ValidateIntfProvisionedForRelay(d *db.DB, ifName string, prefixIp string, entry *db.Value) (bool, error) {
	var tblList string

	intfType, _, ierr := getIntfTypeByName(ifName)
	if intfType == IntfTypeUnset || ierr != nil {
		log.Info("ValidateIntfProvisionedForRelay - Invalid interface type IntfTypeUnset")
		return false, errors.New("Invalid InterfaceType")
	}

	// get all the IP addresses on this interface, refer to the intf table name
	intTbl := IntfTypeTblMap[intfType]
	tblList = intTbl.cfgDb.intfTN

	if entry == nil {
		ent, dbErr := d.GetEntry(&db.TableSpec{Name: tblList}, db.Key{Comp: []string{ifName}})
		entry = &ent
		if dbErr != nil {
			log.Warning("Failed to read entry from config DB, " + tblList + " " + ifName)
			return false, nil
		}
	}

	//check if dhcp_sever is provisioned for ipv4
	if strings.Contains(prefixIp, ".") || strings.Contains(prefixIp, "ipv4") {
		log.V(2).Info("ValidateIntfProvisionedForRelay  - IPv4Check")
		log.V(2).Info(entry)
		if len(entry.Field["dhcp_servers@"]) > 0 {
			return true, nil
		}
		//} else if (strings.Contains(prefixIp, ":") && numIpv6 < 2) || strings.Contains(prefixIp, "ipv6") {
	} else if (strings.Contains(prefixIp, ":")) || strings.Contains(prefixIp, "ipv6") {
		//check if dhcpv6_sever is provisioned for ipv6
		log.V(2).Info("ValidateIntfProvisionedForRelay  - IPv6Check")
		log.V(2).Info(entry)
		if len(entry.Field["dhcpv6_servers@"]) > 0 {
			return true, nil
		}
	}
	return false, nil
}

func handleIntfIPGetByTargetURI(inParams XfmrParams, targetUriPath string, ifName string, intfObj *ocbinds.OpenconfigInterfaces_Interfaces_Interface) error {
	var ipMap map[string]db.Value
	var err error

	pathInfo := NewPathInfo(inParams.uri)
	ipAddr := pathInfo.Var("ip")
	ipStr, _ := getNormalizedIpStr(ipAddr)
	i32 := uint32(0)
	intfType, _, ierr := getIntfTypeByName(ifName)
	if intfType == IntfTypeUnset || ierr != nil {
		errStr := "Invalid interface type IntfTypeUnset"
		log.Info("YangToDb_intf_subintf_ip_xfmr : uri:" + inParams.uri + ": " + errStr)
		return errors.New(errStr)
	}
	intTbl := IntfTypeTblMap[intfType]

	if len(ipAddr) > 0 {
		// Check if the given IP is configured on interface
		keyPattern := ifName + ":" + ipStr + "/*"
		ipKeys, err := inParams.dbs[db.ApplDB].GetKeysByPattern(&db.TableSpec{Name: intTbl.appDb.intfTN}, keyPattern)
		if err != nil || len(ipKeys) == 0 {
			return tlerr.NotFound("Resource not found")
		}
	}

	if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv4/addresses/address/config") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv4/addresses/address/config") {
		ipMap, err = getIntfIpByName(inParams.dbs[db.ConfigDB], intTbl.cfgDb.intfTN, ifName, true, false, ipAddr)
		log.Info("handleIntfIPGetByTargetURI : ipv4 config ipMap - : ", ipMap)
		convertIpMapToOC(ipMap, intfObj, false, i32)
	} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv6/addresses/address/config") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv6/addresses/address/config") {
		ipMap, err = getIntfIpByName(inParams.dbs[db.ConfigDB], intTbl.cfgDb.intfTN, ifName, false, true, ipAddr)
		log.Info("handleIntfIPGetByTargetURI : ipv6 config ipMap - : ", ipMap)
		convertIpMapToOC(ipMap, intfObj, false, i32)
	} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv4/addresses/address/state") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv4/addresses/address/state") {
		ipMap, err = getIntfIpByName(inParams.dbs[db.ApplDB], intTbl.appDb.intfTN, ifName, true, false, ipAddr)
		log.Info("handleIntfIPGetByTargetURI : ipv4 state ipMap - : ", ipMap)
		convertIpMapToOC(ipMap, intfObj, true, i32)
	} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv6/addresses/address/state") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv6/addresses/address/state") {
		ipMap, err = getIntfIpByName(inParams.dbs[db.ApplDB], intTbl.appDb.intfTN, ifName, false, true, ipAddr)
		log.Info("handleIntfIPGetByTargetURI : ipv6 state ipMap - : ", ipMap)
		convertIpMapToOC(ipMap, intfObj, true, i32)
	} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv4/addresses") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv4/addresses") {
		ipMap, err = getIntfIpByName(inParams.dbs[db.ConfigDB], intTbl.cfgDb.intfTN, ifName, true, false, ipAddr)
		if err == nil {
			log.Info("handleIntfIPGetByTargetURI : ipv4 config ipMap - : ", ipMap)
			convertIpMapToOC(ipMap, intfObj, false, i32)
		}
		ipMap, err = getIntfIpByName(inParams.dbs[db.ApplDB], intTbl.appDb.intfTN, ifName, true, false, ipAddr)
		if err == nil {
			log.Info("handleIntfIPGetByTargetURI : ipv4 state ipMap - : ", ipMap)
			convertIpMapToOC(ipMap, intfObj, true, i32)
		}
	} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/ipv6/addresses") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces/subinterface/openconfig-if-ip:ipv6/addresses") {
		ipMap, err = getIntfIpByName(inParams.dbs[db.ConfigDB], intTbl.cfgDb.intfTN, ifName, false, true, ipAddr)
		if err == nil {
			log.Info("handleIntfIPGetByTargetURI : ipv6 config ipMap - : ", ipMap)
			convertIpMapToOC(ipMap, intfObj, false, i32)
		}
		ipMap, err = getIntfIpByName(inParams.dbs[db.ApplDB], intTbl.appDb.intfTN, ifName, false, true, ipAddr)
		if err == nil {
			log.Info("handleIntfIPGetByTargetURI : ipv6 state ipMap - : ", ipMap)
			convertIpMapToOC(ipMap, intfObj, true, i32)
		}
	}
	return err
}
func convertIpMapToOC(intfIpMap map[string]db.Value, ifInfo *ocbinds.OpenconfigInterfaces_Interfaces_Interface, isState bool, subintfid uint32) error {
	var subIntf *ocbinds.OpenconfigInterfaces_Interfaces_Interface_Subinterfaces_Subinterface
	var err error

	if _, ok := ifInfo.Subinterfaces.Subinterface[subintfid]; !ok {
		_, err = ifInfo.Subinterfaces.NewSubinterface(subintfid)
		if err != nil {
			log.Error("Creation of subinterface subtree failed!")
			return err
		}
	}

	subIntf = ifInfo.Subinterfaces.Subinterface[subintfid]
	ygot.BuildEmptyTree(subIntf)
	ygot.BuildEmptyTree(subIntf.Ipv4)
	ygot.BuildEmptyTree(subIntf.Ipv6)

	for ipKey, _ := range intfIpMap {
		log.Info("IP address = ", ipKey)
		ipB, ipNetB, _ := parseCIDR(ipKey)
		v4Flag := false
		v6Flag := false

		var v4Address *ocbinds.OpenconfigInterfaces_Interfaces_Interface_Subinterfaces_Subinterface_Ipv4_Addresses_Address
		var v6Address *ocbinds.OpenconfigInterfaces_Interfaces_Interface_Subinterfaces_Subinterface_Ipv6_Addresses_Address
		if validIPv4(ipB.String()) {
			if _, ok := subIntf.Ipv4.Addresses.Address[ipB.String()]; !ok {
				_, err = subIntf.Ipv4.Addresses.NewAddress(ipB.String())
			}
			v4Address = subIntf.Ipv4.Addresses.Address[ipB.String()]
			v4Flag = true
		} else if validIPv6(ipB.String()) {
			if _, ok := subIntf.Ipv6.Addresses.Address[ipB.String()]; !ok {
				_, err = subIntf.Ipv6.Addresses.NewAddress(ipB.String())
			}
			v6Address = subIntf.Ipv6.Addresses.Address[ipB.String()]
			v6Flag = true
		} else {
			log.Error("Invalid IP address " + ipB.String())
			continue
		}
		if err != nil {
			log.Error("Creation of address subtree failed!")
			return err
		}
		if v4Flag {
			ygot.BuildEmptyTree(v4Address)
			ipStr := new(string)
			*ipStr = ipB.String()
			v4Address.Ip = ipStr
			prfxLen := new(uint8)
			*prfxLen = uint8(ipNetB.Bits())
			if isState {
				v4Address.State.Ip = ipStr
				v4Address.State.PrefixLength = prfxLen
			} else {
				v4Address.Config.Ip = ipStr
				v4Address.Config.PrefixLength = prfxLen
			}
		}
		if v6Flag {
			ygot.BuildEmptyTree(v6Address)
			ipStr := new(string)
			*ipStr = ipB.String()
			v6Address.Ip = ipStr
			prfxLen := new(uint8)
			*prfxLen = uint8(ipNetB.Bits())
			if isState {
				v6Address.State.Ip = ipStr
				v6Address.State.PrefixLength = prfxLen
			} else {
				v6Address.Config.Ip = ipStr
				v6Address.Config.PrefixLength = prfxLen
			}
		}
	}
	return err
}

func convertRoutedVlanIpMapToOC(intfIpMap map[string]db.Value, ifInfo *ocbinds.OpenconfigInterfaces_Interfaces_Interface, isState bool, uriIp string) error {
	var routedVlan *ocbinds.OpenconfigInterfaces_Interfaces_Interface_RoutedVlan
	var err error

	routedVlan = ifInfo.RoutedVlan
	ygot.BuildEmptyTree(routedVlan)
	ygot.BuildEmptyTree(routedVlan.Ipv4)
	ygot.BuildEmptyTree(routedVlan.Ipv6)

	uriIpStr, _ := getNormalizedIpStr(uriIp)
	for ipKey, _ := range intfIpMap {
		log.Info("IP address = ", ipKey)
		ipB, ipNetB, _ := parseCIDR(ipKey)
		v4Flag := false
		v6Flag := false

		var v4Address *ocbinds.OpenconfigInterfaces_Interfaces_Interface_RoutedVlan_Ipv4_Addresses_Address
		var v6Address *ocbinds.OpenconfigInterfaces_Interfaces_Interface_RoutedVlan_Ipv6_Addresses_Address
		keyIpB := ipB.String()
		if ipB.String() == uriIpStr {
			keyIpB = uriIp
		}
		if validIPv4(ipB.String()) {
			if _, ok := routedVlan.Ipv4.Addresses.Address[keyIpB]; !ok {
				_, err = routedVlan.Ipv4.Addresses.NewAddress(keyIpB)
			}
			v4Address = routedVlan.Ipv4.Addresses.Address[keyIpB]
			v4Flag = true
		} else if validIPv6(ipB.String()) {
			ipv6Key := new(string)
			*ipv6Key = keyIpB
			if _, ok := routedVlan.Ipv6.Addresses.Address[*ipv6Key]; !ok {
				_, err = routedVlan.Ipv6.Addresses.NewAddress(*ipv6Key)
			}
			v6Address = routedVlan.Ipv6.Addresses.Address[*ipv6Key]
			v6Flag = true
		} else {
			log.Warning("Invalid IP address " + ipB.String())
			continue
		}
		if err != nil {
			log.Warning("Creation of address subtree failed!")
			return err
		}
		if v4Flag {
			ygot.BuildEmptyTree(v4Address)
			ipStr := new(string)
			*ipStr = keyIpB
			v4Address.Ip = ipStr
			prfxLen := new(uint8)
			*prfxLen = uint8(ipNetB.Bits())
			if isState {
				v4Address.State.Ip = ipStr
				v4Address.State.PrefixLength = prfxLen
			} else {
				v4Address.Config.Ip = ipStr
				v4Address.Config.PrefixLength = prfxLen
			}
		}
		if v6Flag {
			ygot.BuildEmptyTree(v6Address)
			ipStr := new(string)
			*ipStr = keyIpB
			v6Address.Ip = ipStr
			prfxLen := new(uint8)
			*prfxLen = uint8(ipNetB.Bits())
			if isState {
				v6Address.State.Ip = ipStr
				v6Address.State.PrefixLength = prfxLen
			} else {
				v6Address.Config.Ip = ipStr
				v6Address.Config.PrefixLength = prfxLen
			}
		}
	}
	return err
}

var DbToYang_intf_ip_addr_xfmr SubTreeXfmrDbToYang = func(inParams XfmrParams) error {
	var err error
	intfsObj := getIntfsRoot(inParams.ygRoot)
	pathInfo := NewPathInfo(inParams.uri)
	uriIfName := pathInfo.Var("name")
	ifName := uriIfName

	targetUriPath := pathInfo.YangPath
	log.Infof("DbToYang_intf_ip_addr_xfmr: uri:%v path:%v", inParams.uri, targetUriPath)

	reqPathInfo := NewPathInfo(inParams.requestUri)
	requestUriPath := reqPathInfo.YangPath
	var reqUriIfName string = reqPathInfo.Var("name")

	if (inParams.oper == GET) &&
		((requestUriPath == "/openconfig-interfaces:interfaces" || requestUriPath == "/openconfig-interfaces:interfaces/interface") && reqUriIfName == "") {
		_, present := inParams.txCache.Load("interface_subinterface_ip_read_once")
		if present {
			log.Info("DbToYang_intf_ip_addr_xfmr, top level GET, interface_subinterface_ip_read_once already cached")
			return nil
		}

		intfTypeList := [2]E_InterfaceType{IntfTypeEthernet, IntfTypePortChannel}

		// Get IP from all configDb table interfaces
		for i := 0; i < len(intfTypeList); i++ {
			intfTbl := IntfTypeTblMap[intfTypeList[i]]

			handleAllIntfIPGetForTable(inParams, intfTbl.cfgDb.intfTN, false)
		}

		// Get IP from applDb INTF_TABLE interfaces
		handleAllIntfIPGetForTable(inParams, "INTF_TABLE", true)

		inParams.txCache.Store("interface_subinterface_ip_read_once", true)
		return nil
	} else {
		// Handle GET requests for given interface
		var intfObj *ocbinds.OpenconfigInterfaces_Interfaces_Interface
		ifName = *(&uriIfName)

		intfType, _, _ := getIntfTypeByName(ifName)
		if IntfTypeVlan == intfType {
			return nil
		}

		if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/subinterfaces") {
			if intfsObj != nil && intfsObj.Interface != nil && len(intfsObj.Interface) > 0 {
				var ok bool = false
				if intfObj, ok = intfsObj.Interface[uriIfName]; !ok {
					intfObj, _ = intfsObj.NewInterface(uriIfName)
				}
				ygot.BuildEmptyTree(intfObj)
				if intfObj.Subinterfaces == nil {
					ygot.BuildEmptyTree(intfObj.Subinterfaces)
				}
			} else {
				ygot.BuildEmptyTree(intfsObj)
				intfObj, _ = intfsObj.NewInterface(uriIfName)
				ygot.BuildEmptyTree(intfObj)
			}

			err = handleIntfIPGetByTargetURI(inParams, targetUriPath, ifName, intfObj)
			if err != nil {
				return err
			}

		} else {
			err = errors.New("Invalid URI : " + targetUriPath)
		}
	}

	return err
}

var YangToDb_intf_ip_addr_xfmr SubTreeXfmrYangToDb = func(inParams XfmrParams) (map[string]map[string]db.Value, error) {
	var err, oerr error
	subOpMap := make(map[db.DBNum]map[string]map[string]db.Value)
	subIntfmap := make(map[string]map[string]db.Value)
	subIntfmap_del := make(map[string]map[string]db.Value)
	var value db.Value
	var overlapIP string

	pathInfo := NewPathInfo(inParams.uri)
	uriIfName := pathInfo.Var("name")
	idx := pathInfo.Var("index")
	i64, err := strconv.ParseUint(idx, 10, 32)
	i32 := uint32(i64)
	ifName := uriIfName

	sonicIfName := &uriIfName

	log.Infof("YangToDb_intf_ip_addr_xfmr: Interface name retrieved from alias : %s is %s", ifName, *sonicIfName)
	ifName = *sonicIfName
	intfType, _, ierr := getIntfTypeByName(ifName)

	if IntfTypeVlan == intfType {
		return subIntfmap, nil
	}

	intfsObj := getIntfsRoot(inParams.ygRoot)
	if intfsObj == nil || len(intfsObj.Interface) < 1 {
		log.Info("YangToDb_intf_subintf_ip_xfmr : IntfsObj/interface list is empty.")
		return subIntfmap, errors.New("IntfsObj/Interface is not specified")
	}

	if ifName == "" {
		errStr := "Interface KEY not present"
		log.Info("YangToDb_intf_subintf_ip_xfmr : " + errStr)
		return subIntfmap, errors.New(errStr)
	}

	if intfType == IntfTypeUnset || ierr != nil {
		errStr := "Invalid interface type IntfTypeUnset"
		log.Info("YangToDb_intf_subintf_ip_xfmr : " + errStr)
		return subIntfmap, errors.New(errStr)
	}
	/* Set invokeCRUSubtreeOnce flag to invoke subtree once */
	if inParams.invokeCRUSubtreeOnce != nil {
		*inParams.invokeCRUSubtreeOnce = true
	}

	/* Validate if DHCP_Relay is provisioned on the interface */
	prefixType := ""
	if strings.Contains(inParams.uri, "ipv4") {
		prefixType = "ipv4"
	} else if strings.Contains(inParams.uri, "ipv6") {
		prefixType = "ipv6"
	}

	if inParams.oper == DELETE {
		dhcpProv, _ := ValidateIntfProvisionedForRelay(inParams.d, ifName, prefixType, nil)
		if dhcpProv {
			errStr := "IP address cannot be deleted. DHCP Relay is configured on the interface."
			return subIntfmap, tlerr.InvalidArgsError{Format: errStr}
		}
	}

	if _, ok := intfsObj.Interface[uriIfName]; !ok {
		errStr := "Interface entry not found in Ygot tree, ifname: " + ifName
		log.Info("YangToDb_intf_subintf_ip_xfmr : " + errStr)
		return subIntfmap, errors.New(errStr)
	}

	intTbl := IntfTypeTblMap[intfType]
	tblName, _ := getIntfTableNameByDBId(intTbl, inParams.curDb)
	intfObj := intfsObj.Interface[uriIfName]

	if intfObj.Subinterfaces == nil || len(intfObj.Subinterfaces.Subinterface) < 1 {
		// Handling the scenario for Interface instance delete at interfaces/interface[name] level or subinterfaces container level
		if inParams.oper == DELETE {
			log.Info("Top level Interface instance delete or subinterfaces container delete for Interface: ", ifName)
			return intf_ip_addr_del(inParams.d, ifName, tblName, nil)
		}
		errStr := "SubInterface node doesn't exist"
		log.Info("YangToDb_intf_subintf_ip_xfmr : " + errStr)
		err = tlerr.InvalidArgsError{Format: errStr}
		return subIntfmap, err
	}
	if _, ok := intfObj.Subinterfaces.Subinterface[i32]; !ok {
		log.Info("YangToDb_intf_subintf_ip_xfmr : No IP address handling required")
		errStr := "SubInterface index 0 doesn't exist"
		err = tlerr.InvalidArgsError{Format: errStr}
		return subIntfmap, err
	}

	subIntfObj := intfObj.Subinterfaces.Subinterface[i32]
	if inParams.oper == DELETE {
		return intf_ip_addr_del(inParams.d, ifName, tblName, subIntfObj)
	}

	entry, dbErr := inParams.d.GetEntry(&db.TableSpec{Name: intTbl.cfgDb.intfTN}, db.Key{Comp: []string{ifName}})
	if dbErr != nil || !entry.IsPopulated() {
		ifdb := make(map[string]string)
		ifdb["NULL"] = "NULL"
		value := db.Value{Field: ifdb}
		if _, ok := subIntfmap[tblName]; !ok {
			subIntfmap[tblName] = make(map[string]db.Value)
		}
		subIntfmap[tblName][ifName] = value

	}
	if subIntfObj.Ipv4 != nil && subIntfObj.Ipv4.Addresses != nil {
		for ip := range subIntfObj.Ipv4.Addresses.Address {
			addr := subIntfObj.Ipv4.Addresses.Address[ip]
			if addr.Config != nil {
				if addr.Config.Ip == nil {
					addr.Config.Ip = new(string)
					*addr.Config.Ip = ip
				}
				log.Info("Ip:=", *addr.Config.Ip)
				if addr.Config.PrefixLength == nil {
					log.Error("Prefix Length empty!")
					errStr := "Prefix Length not present"
					err = tlerr.InvalidArgsError{Format: errStr}
					return subIntfmap, err
				}
				log.Info("prefix:=", *addr.Config.PrefixLength)

				ipStr, _ := getNormalizedIpStr(*addr.Config.Ip)
				ipPref := ipStr + "/" + strconv.Itoa(int(*addr.Config.PrefixLength))
				/* Check for IP overlap */
				overlapIP, oerr = validateIpOverlap(inParams.d, ifName, ipPref, tblName, true)

				m := make(map[string]string)
				intf_key := intf_intf_tbl_key_gen(ifName, *addr.Config.Ip, int(*addr.Config.PrefixLength), "|")
				m["family"] = "IPv4"

				value := db.Value{Field: m}
				if _, ok := subIntfmap[tblName]; !ok {
					subIntfmap[tblName] = make(map[string]db.Value)
				}
				subIntfmap[tblName][intf_key] = value
				if log.V(3) {
					log.Info("tblName :", tblName, " intf_key: ", intf_key, " data : ", value)
				}
			}
		}
	}
	if subIntfObj.Ipv6 != nil && subIntfObj.Ipv6.Addresses != nil {
		for ip := range subIntfObj.Ipv6.Addresses.Address {
			addr := subIntfObj.Ipv6.Addresses.Address[ip]
			if addr.Config != nil {
				if addr.Config.Ip == nil {
					addr.Config.Ip = new(string)
					*addr.Config.Ip = ip
				}
				log.Info("Ipv6 IP:=", *addr.Config.Ip)
				if addr.Config.PrefixLength == nil {
					log.Error("Prefix Length empty!")
					errStr := "Prefix Length not present"
					err = tlerr.InvalidArgsError{Format: errStr}
					return subIntfmap, err
				}
				log.Info("Ipv6 prefix:=", *addr.Config.PrefixLength)

				/* Check for IPv6 overlap */
				ipStr, _ := getNormalizedIpStr(*addr.Config.Ip)
				ipPref := ipStr + "/" + strconv.Itoa(int(*addr.Config.PrefixLength))
				overlapIP, oerr = validateIpOverlap(inParams.d, ifName, ipPref, tblName, true)

				m := make(map[string]string)

				intf_key := intf_intf_tbl_key_gen(ifName, *addr.Config.Ip, int(*addr.Config.PrefixLength), "|")

				m["family"] = "IPv6"

				value := db.Value{Field: m}
				if _, ok := subIntfmap[tblName]; !ok {
					subIntfmap[tblName] = make(map[string]db.Value)
				}
				subIntfmap[tblName][intf_key] = value
				log.Info("tblName :", tblName, "intf_key: ", intf_key, "data : ", value)
			}
		}
	}

	if oerr != nil {
		if overlapIP == "" {
			log.Error(oerr)
			return nil, tlerr.InvalidArgsError{Format: oerr.Error()}
		} else {
			subIntfmap_del[tblName] = make(map[string]db.Value)
			key := ifName + "|" + overlapIP
			subIntfmap_del[tblName][key] = value
			subOpMap[db.ConfigDB] = subIntfmap_del
			log.Info("subOpMap: ", subOpMap)
			inParams.subOpDataMap[DELETE] = &subOpMap
		}
	}

	log.Info("YangToDb_intf_subintf_ip_xfmr : subIntfmap : ", subIntfmap)
	return subIntfmap, err
}

/* Check for IP overlap */
func validateIpOverlap(d *db.DB, intf string, ipPref string, tblName string, isIntfIp bool) (string, error) {
	log.Info("Checking for IP overlap ....")

	ipA, ipNetA, err := parseCIDR(ipPref)
	if err != nil {
		log.Info("Failed to parse IP address: ", ipPref)
		return "", err
	}

	var allIntfKeys []db.Key

	for key := range IntfTypeTblMap {
		intTbl := IntfTypeTblMap[key]
		keys, err := d.GetKeys(&db.TableSpec{Name: intTbl.cfgDb.intfTN})
		if err != nil {
			log.Info("Failed to get keys; err=%v", err)
			return "", err
		}
		allIntfKeys = append(allIntfKeys, keys...)
	}

	if len(allIntfKeys) > 0 {
		for _, key := range allIntfKeys {
			if len(key.Comp) < 2 {
				continue
			}
			ipB, ipNetB, perr := parseCIDR(key.Get(1))
			//Check if key has IP, if not continue
			if perr != nil {
				continue
			}
			if ipNetA.Contains(ipB) || ipNetB.Contains(ipA) {
				if log.V(3) {
					log.Info("IP: ", ipPref, " overlaps with ", key.Get(1), " of ", key.Get(0))
				}

				//Handle IP overlap across different interface
				_, _, ierr := getIntfTypeByName(key.Get(0))
				if ierr != nil {
					log.Errorf("Extracting Interface type for Interface: %s failed!", key.Get(0))
					return "", ierr
				}
				if intf != key.Get(0) {
					errStr := "IP " + ipPref + " overlaps with IP or IP Anycast " + key.Get(1) + " of Interface " + key.Get(0)
					return "", errors.New(errStr)
				}
			}
		}
	}
	return "", nil
}

func utlCheckAndRetrievePrimaryIPConfigured(ipMap map[string]db.Value) (bool, string) {
	for ipKey, _ := range ipMap {
		return true, ipKey
	}
	return false, ""
}

func intf_intf_tbl_key_gen(intfName string, ip string, prefixLen int, keySep string) string {
	ipStr, _ := getNormalizedIpStr(ip)
	return intfName + keySep + ipStr + "/" + strconv.Itoa(prefixLen)
}
func parseCIDR(ipPref string) (netaddr.IP, netaddr.IPPrefix, error) {
	prefIdx := strings.LastIndexByte(ipPref, '/')
	if prefIdx <= 0 {
		return netaddr.IP{}, netaddr.IPPrefix{}, fmt.Errorf("Invalid Prefix(%q): no'/'", ipPref)
	}
	prefLen, _ := strconv.Atoi(ipPref[prefIdx+1:])
	ipA, err := netaddr.ParseIP(ipPref[:prefIdx])
	if err != nil {
		log.Infof("parseCIDR: Failed to parse IP address:%s : err : %s ", ipPref, err)
		return netaddr.IP{}, netaddr.IPPrefix{}, fmt.Errorf("Failed to parse IP address: %s", ipPref)
	}

	ipNetA, _ := ipA.Prefix(uint8(prefLen))
	return ipA, ipNetA, nil
}
func getIntfIpByName(dbCl *db.DB, tblName string, ifName string, ipv4 bool, ipv6 bool, ip string) (map[string]db.Value, error) {
	var err error
	intfIpMap := make(map[string]db.Value)
	all := true
	if !ipv4 || !ipv6 {
		all = false
	}
	log.V(3).Info("Updating Interface IP Info from DB to Internal DS for Interface Name : ", ifName)

	keys, err := doGetIntfIpKeys(dbCl, tblName, ifName)
	if log.V(3) {
		log.Infof("Found %d keys for (%v)(%v)", len(keys), tblName, ifName)
	}
	if err != nil {
		return intfIpMap, err
	}
	for _, key := range keys {
		if len(key.Comp) < 2 {
			continue
		}
		if key.Get(0) != ifName {
			continue
		}
		if len(key.Comp) > 2 {
			for i := range key.Comp {
				if i == 0 || i == 1 {
					continue
				}
				key.Comp[1] = key.Comp[1] + ":" + key.Comp[i]
			}
		}
		if !all {
			ipB, _, _ := parseCIDR(key.Get(1))
			if (validIPv4(ipB.String()) && (!ipv4)) ||
				(validIPv6(ipB.String()) && (!ipv6)) {
				continue
			}
			if ip != "" {
				ipB_exp, _ := getNormalizedIpStr(ipB.String())
				ip_exp, _ := getNormalizedIpStr(ip)
				if ipB_exp != ip_exp {
					continue
				}
			}
		}

		ipInfo, _ := dbCl.GetEntry(&db.TableSpec{Name: tblName}, db.Key{Comp: []string{key.Get(0), key.Get(1)}})
		intfIpMap[key.Get(1)] = ipInfo
	}
	return intfIpMap, err
}

/* Get all IP keys for given interface */
func doGetIntfIpKeys(d *db.DB, tblName string, intfName string) ([]db.Key, error) {
	var ipKeys []db.Key
	var err error

	if intfName != "" {
		ts := db.TableSpec{Name: tblName + d.Opts.KeySeparator + intfName}
		ipKeys, err = d.GetKeys(&ts)
	} else {
		ipKeys, err = d.GetKeys(&db.TableSpec{Name: tblName})
	}
	if log.V(3) {
		log.Infof("doGetIntfIpKeys for intfName: %v  tblName:%v  ipKeys: %v", intfName, tblName, ipKeys)
	}
	return ipKeys, err
}
func validIPv4(ipAddress string) bool {
	/* Dont allow ip addresses that start with "0." or "255."*/
	if strings.HasPrefix(ipAddress, "0.") || strings.HasPrefix(ipAddress, "255.") {
		log.Info("validIP: IP is reserved ", ipAddress)
		return false
	}

	ip, err := netaddr.ParseIP(ipAddress)
	if err != nil {
		log.Infof("validIPv4: Failed to parse IP address %s : err : %s", ipAddress, err)
		return false
	}

	ipAddress = strings.Trim(ipAddress, " ")

	re, _ := regexp.Compile(`^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$`)
	if re.MatchString(ipAddress) {
		return validIP(ip)
	}
	return false
}

func validIPv6(ipAddress string) bool {
	ip, err := netaddr.ParseIP(ipAddress)
	if err != nil {
		log.Infof("validIPv6: Failed to parse IP address %s : err : %s", ipAddress, err)
		return false
	}
	ipAddress = strings.Trim(ipAddress, " ")

	re, _ := regexp.Compile(`(([0-9a-fA-F]{1,4}:){7,7}[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,7}:|([0-9a-fA-F]{1,4}:){1,6}:[0-9a-fA-F]{1,4}|([0-9a-fA-F]{1,4}:){1,5}(:[0-9a-fA-F]{1,4}){1,2}|([0-9a-fA-F]{1,4}:){1,4}(:[0-9a-fA-F]{1,4}){1,3}|([0-9a-fA-F]{1,4}:){1,3}(:[0-9a-fA-F]{1,4}){1,4}|([0-9a-fA-F]{1,4}:){1,2}(:[0-9a-fA-F]{1,4}){1,5}|[0-9a-fA-F]{1,4}:((:[0-9a-fA-F]{1,4}){1,6})|:((:[0-9a-fA-F]{1,4}){1,7}|:)|fe80:(:[0-9a-fA-F]{0,4}){0,4}%[0-9a-zA-Z]{1,}|::(ffff(:0{1,4}){0,1}:){0,1}((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])|([0-9a-fA-F]{1,4}:){1,4}:((25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9])\.){3,3}(25[0-5]|(2[0-4]|1{0,1}[0-9]){0,1}[0-9]))`)
	if re.MatchString(ipAddress) {
		return validIP(ip)
	}
	return false
}
func validIP(ip netaddr.IP) bool {
	if ip.IsUnspecified() || ip.IsLoopback() || ip.IsMulticast() {
		return false
	}
	return true
}

func getIntfTableNameByDBId(intftbl IntfTblData, curDb db.DBNum) (string, error) {

	var tblName string

	switch curDb {
	case db.ConfigDB:
		tblName = intftbl.cfgDb.intfTN
	case db.ApplDB:
		tblName = intftbl.appDb.intfTN
	case db.StateDB:
		tblName = intftbl.stateDb.intfTN
	default:
		tblName = intftbl.cfgDb.intfTN
	}

	return tblName, nil
}
func intf_ip_addr_del(d *db.DB, ifName string, tblName string, subIntf *ocbinds.OpenconfigInterfaces_Interfaces_Interface_Subinterfaces_Subinterface) (map[string]map[string]db.Value, error) {
	var err error
	subIntfmap := make(map[string]map[string]db.Value)
	intfIpMap := make(map[string]db.Value)

	// Handles the case when the delete request at subinterfaces/subinterface[index = 0]
	if subIntf == nil || (subIntf.Ipv4 == nil && subIntf.Ipv6 == nil) {
		ipMap, _ := getIntfIpByName(d, tblName, ifName, true, true, "")
		if len(ipMap) > 0 {
			for k, v := range ipMap {
				intfIpMap[k] = v
			}
		}
	}

	// This handles the delete for a specific IPv4 address or a group of IPv4 addresses
	if subIntf != nil && subIntf.Ipv4 != nil {
		if subIntf.Ipv4.Addresses != nil {
			if len(subIntf.Ipv4.Addresses.Address) < 1 {
				ipMap, _ := getIntfIpByName(d, tblName, ifName, true, false, "")
				if len(ipMap) > 0 {
					for k, v := range ipMap {
						intfIpMap[k] = v
					}
				}
			} else {
				for ip := range subIntf.Ipv4.Addresses.Address {
					ipMap, _ := getIntfIpByName(d, tblName, ifName, true, false, ip)

					if len(ipMap) > 0 {
						for k, v := range ipMap {
							// Primary IPv4 delete
							ifIpMap, _ := getIntfIpByName(d, tblName, ifName, true, false, "")

							checkIPCfgred, _ := utlCheckAndRetrievePrimaryIPConfigured(ifIpMap)

							if checkIPCfgred {
								intfIpMap[k] = v
							}
						}
					}
				}
			}
		} else {
			// Case when delete request is at IPv4 container level
			ipMap, _ := getIntfIpByName(d, tblName, ifName, true, false, "")
			if len(ipMap) > 0 {
				for k, v := range ipMap {
					intfIpMap[k] = v
				}
			}
		}
	}

	// This handles the delete for a specific IPv6 address or a group of IPv6 addresses
	if subIntf != nil && subIntf.Ipv6 != nil {
		if subIntf.Ipv6.Addresses != nil {
			if len(subIntf.Ipv6.Addresses.Address) < 1 {
				ipMap, _ := getIntfIpByName(d, tblName, ifName, false, true, "")
				if len(ipMap) > 0 {
					for k, v := range ipMap {
						intfIpMap[k] = v
					}
				}
			} else {
				for ip := range subIntf.Ipv6.Addresses.Address {
					ipMap, _ := getIntfIpByName(d, tblName, ifName, false, true, ip)

					if len(ipMap) > 0 {
						for k, v := range ipMap {
							intfIpMap[k] = v
						}
					}
				}
			}
		} else {
			// Case when the delete request is at IPv6 container level
			ipMap, _ := getIntfIpByName(d, tblName, ifName, false, true, "")
			if len(ipMap) > 0 {
				for k, v := range ipMap {
					intfIpMap[k] = v
				}
			}
		}
	}
	if len(intfIpMap) > 0 {
		if _, ok := subIntfmap[tblName]; !ok {
			subIntfmap[tblName] = make(map[string]db.Value)
		}
		var data db.Value
		for k := range intfIpMap {
			ifKey := ifName + "|" + k
			subIntfmap[tblName][ifKey] = data
		}
		intfIpCnt := 0
		_ = interfaceIPcount(tblName, d, &ifName, &intfIpCnt)
		/* Delete interface from interface table if no other interface attributes/ip */
		ipCntAfterDeletion := intfIpCnt - len(intfIpMap)
		if check_if_delete_l3_intf_entry(d, tblName, ifName, ipCntAfterDeletion, nil) {
			if _, ok := subIntfmap[tblName]; !ok {
				subIntfmap[tblName] = make(map[string]db.Value)
			}
			subIntfmap[tblName][ifName] = data
		}
	}
	log.Info("Delete IP address list ", subIntfmap, " ", err)
	return subIntfmap, err
}
func interfaceIPcount(tblName string, d *db.DB, intfName *string, ipCnt *int) error {
	ipKeys, _ := d.GetKeysPattern(&db.TableSpec{Name: tblName}, db.Key{Comp: []string{*intfName, "*"}})
	*ipCnt = len(ipKeys)
	return nil
}

func routed_vlan_ip_addr_del(d *db.DB, ifName string, tblName string, routedVlanIntf *ocbinds.OpenconfigInterfaces_Interfaces_Interface_RoutedVlan) (map[string]map[string]db.Value, error) {
	var err error
	vlanIntfmap := make(map[string]map[string]db.Value)
	intfIpMap := make(map[string]db.Value)

	// Handles the case when the delete request at interfaces/interface[name] or at routed-vlan
	if routedVlanIntf == nil || (routedVlanIntf.Ipv4 == nil && routedVlanIntf.Ipv6 == nil) {
		ipMap, _ := getIntfIpByName(d, tblName, ifName, true, true, "")
		if len(ipMap) > 0 {
			for k, v := range ipMap {
				intfIpMap[k] = v
			}
		}
	}

	// This handles the delete for a specific IPv4 address or a group of IPv4 addresses
	if routedVlanIntf != nil && routedVlanIntf.Ipv4 != nil {
		if routedVlanIntf.Ipv4.Addresses != nil {
			if len(routedVlanIntf.Ipv4.Addresses.Address) < 1 {
				ipMap, _ := getIntfIpByName(d, tblName, ifName, true, false, "")
				if len(ipMap) > 0 {
					for k, v := range ipMap {
						intfIpMap[k] = v
					}
				}
			} else {
				for ip := range routedVlanIntf.Ipv4.Addresses.Address {
					ipMap, _ := getIntfIpByName(d, tblName, ifName, true, false, ip)
					if len(ipMap) > 0 {
						for k, v := range ipMap {
							intfIpMap[k] = v
						}
					}
				}
			}
		} else {
			// Case when delete request is at IPv4 container level
			ipMap, _ := getIntfIpByName(d, tblName, ifName, true, false, "")
			if len(ipMap) > 0 {
				for k, v := range ipMap {
					intfIpMap[k] = v
				}
			}
		}
	}

	// This handles the delete for a specific IPv6 address or a group of IPv6 addresses
	if routedVlanIntf != nil && routedVlanIntf.Ipv6 != nil {
		if routedVlanIntf.Ipv6.Addresses != nil {
			if len(routedVlanIntf.Ipv6.Addresses.Address) < 1 {
				ipMap, _ := getIntfIpByName(d, tblName, ifName, false, true, "")
				if len(ipMap) > 0 {
					for k, v := range ipMap {
						intfIpMap[k] = v
					}
				}
			} else {
				for ip := range routedVlanIntf.Ipv6.Addresses.Address {
					ipMap, _ := getIntfIpByName(d, tblName, ifName, false, true, ip)

					if len(ipMap) > 0 {
						for k, v := range ipMap {
							intfIpMap[k] = v
						}
					}
				}
			}
		} else {
			// Case when the delete request is at IPv6 container level
			ipMap, _ := getIntfIpByName(d, tblName, ifName, false, true, "")
			if len(ipMap) > 0 {
				for k, v := range ipMap {
					intfIpMap[k] = v
				}
			}
		}
	}

	vlanIntfIpCount := 0
	_ = interfaceIPcount(tblName, d, &ifName, &vlanIntfIpCount)
	var data db.Value

	// There is atleast one IP Address Configured on Vlan Intf
	// Add the key "<ifname>|<IP>" to the Map
	if len(intfIpMap) > 0 {
		if _, ok := vlanIntfmap[tblName]; !ok {
			vlanIntfmap[tblName] = make(map[string]db.Value)
		}

		for k := range intfIpMap {
			ifKey := ifName + "|" + k
			vlanIntfmap[tblName][ifKey] = data
		}
	}

	// Case-1: Last IP Address getting deleted on Vlan Interface
	// Case-2: Interface Vlan getting deleted with L3 Attributes Present
	ipCntAfterDeletion := vlanIntfIpCount - len(intfIpMap)
	IntfMapObj, dberr := d.GetEntry(&db.TableSpec{Name: tblName}, db.Key{Comp: []string{ifName}})
	if dberr == nil && IntfMapObj.IsPopulated() && ipCntAfterDeletion == 0 {
		IntfMap := IntfMapObj.Field
		_, nullValPresent := IntfMap["NULL"]
		// NULL indicates atleast one a) IP Address Config
		// So delete only when it is the Last IP
		if len(IntfMap) == 1 && nullValPresent {
			if _, ok := vlanIntfmap[tblName]; !ok {
				vlanIntfmap[tblName] = make(map[string]db.Value)
			}
			vlanIntfmap[tblName][ifName] = data
		}
		// Case-2: If deletion at parent container(routedVlanIntf)
		if routedVlanIntf == nil {
			if _, ok := vlanIntfmap[tblName]; !ok {
				vlanIntfmap[tblName] = make(map[string]db.Value)
			}
			vlanIntfmap[tblName][ifName] = data
		}
	}

	if log.V(3) {
		log.Info("routed_vlan_ip_addr_del: Delete IP address list ", vlanIntfmap, " ", err)
	}
	return vlanIntfmap, err
}

func check_if_delete_l3_intf_entry(d *db.DB, tblName string, ifName string, ipCnt int, intfEntry *db.Value) bool {
	if intfEntry == nil {
		entry, err := d.GetEntry(&db.TableSpec{Name: tblName}, db.Key{Comp: []string{ifName}})
		if err != nil {
			// Failed to read entry from config DB
			return false
		}
		intfEntry = &entry
	}
	if ipCnt == 0 && intfEntry.IsPopulated() {
		intfEntryMap := intfEntry.Field
		_, nullValPresent := intfEntryMap["NULL"]
		/* Note: Unbinding shouldn't happen if VRF config is associated with interface.
		   Hence, we check for map length and only if NULL value is present */
		if len(intfEntryMap) == 1 && nullValPresent {
			return true
		}
	}
	return false
}

var Subscribe_intf_ip_addr_xfmr = func(inParams XfmrSubscInParams) (XfmrSubscOutParams, error) {
	if log.V(3) {
		log.Info("Entering Subscribe_intf_ip_addr_xfmr")
	}
	var err error
	var result XfmrSubscOutParams

	pathInfo := NewPathInfo(inParams.uri)
	origTargetUriPath := pathInfo.YangPath

	log.Infof("Subscribe_intf_ip_addr_xfmr:- subscProc:%v URI: %s", inParams.subscProc, inParams.uri)
	log.Infof("Subscribe_intf_ip_addr_xfmr:- Target URI path: %s", origTargetUriPath)

	// When the subscribe subtree is invoked in the GET or CRUD context the inParams.subscProc is set to TRANSLATE_EXISTS
	if inParams.subscProc == TRANSLATE_EXISTS {
		// Defer the DB resource check done by infra by setting the virtual table to true.
		// Resource checks are now performed within the DbToYang or YangToDb subtree callback.
		result.isVirtualTbl = true
		return result, nil
	}
	if inParams.subscProc == TRANSLATE_SUBSCRIBE {
		isRoutedVlan := false

		ifBasePath := "/openconfig-interfaces:interfaces/interface"
		targetUriPath := origTargetUriPath[len(ifBasePath):]

		if strings.HasPrefix(targetUriPath, "/subinterfaces") {
			targetUriPath = targetUriPath[len("/subinterfaces/subinterface"):]
		} else {
			isRoutedVlan = true
			targetUriPath = targetUriPath[len("/openconfig-vlan:routed-vlan"):]
		}

		if strings.HasPrefix(targetUriPath, "/openconfig-if-ip:ipv4") {
			targetUriPath = targetUriPath[len("/openconfig-if-ip:ipv4/addresses"):]
		} else {
			targetUriPath = targetUriPath[len("/openconfig-if-ip:ipv6/addresses"):]
		}

		if targetUriPath == "" || targetUriPath == "/address" {
			result.isVirtualTbl = true
			log.Info("Subscribe_intf_ip_addr_xfmr:- result.isVirtualTbl: ", result.isVirtualTbl)
			return result, err
		}

		result.onChange = OnchangeEnable
		result.nOpts = &notificationOpts{}
		result.nOpts.pType = OnChange
		result.isVirtualTbl = false

		tableName := ""
		ipKey := ""
		ifKey := ""

		ifKey = pathInfo.StringVar("name", "*")

		addressConfigPath := "/address/config"
		addressStatePath := "/address/state"

		idx := pathInfo.Var("index")
		if ifKey != "" {
			if idx == "0" {
				intfType, _, _ := getIntfTypeByName(ifKey)
				intTbl := IntfTypeTblMap[intfType]
				if targetUriPath == addressStatePath {
					tableName = intTbl.appDb.intfTN
				} else {
					tableName = intTbl.cfgDb.intfTN
				}
			} else {
				err_str := "Subinterfaces not supported"
				return result, tlerr.NotSupported(err_str)
			}
		}

		ipKey = pathInfo.Var("ip")
		if ipKey == "" {
			ipKey = "*"
		}

		if ipKey != "*" {
			uriIpStr, _ := getNormalizedIpStr(ipKey)
			ipKey = uriIpStr + "/*"
		}

		log.Infof("path:%v ifKey:%v, ipKey:%v tbl:[%v]", origTargetUriPath, ifKey, ipKey, tableName)

		keyName := ""
		if targetUriPath == addressConfigPath {
			keyName = ifKey + "|" + ipKey
			if tableName != "" {
				result.dbDataMap = RedisDbSubscribeMap{db.ConfigDB: {tableName: {keyName: {}}}}
			} else {
				if isRoutedVlan {
					result.dbDataMap = RedisDbSubscribeMap{db.ConfigDB: {"VLAN_INTERFACE": {keyName: {}}}}
				} else {
					result.dbDataMap = RedisDbSubscribeMap{db.ConfigDB: {"INTERFACE": {keyName: {}},
						"PORTCHANNEL_INTERFACE": {keyName: {}}}}
				}
			}
		} else if targetUriPath == addressStatePath {
			keyName = ifKey + ":" + ipKey
			if tableName != "" {
				result.dbDataMap = RedisDbSubscribeMap{db.ApplDB: {tableName: {keyName: {KEY_COMP_CNT: "2", DEL_AS_UPDATE: "true"}}}}
			} else {
				result.dbDataMap = RedisDbSubscribeMap{db.ApplDB: {"INTF_TABLE": {keyName: {KEY_COMP_CNT: "2", DEL_AS_UPDATE: "true"}}}}
			}
		}

		log.Info("Subscribe_intf_ip_addr_xfmr:- result dbDataMap: ", result.dbDataMap)
		log.Info("Subscribe_intf_ip_addr_xfmr:- result secDbDataMap: ", result.secDbDataMap)

		return result, err
	}
	result.isVirtualTbl = false
	result.dbDataMap = make(RedisDbSubscribeMap)
	uriIfName := pathInfo.Var("name")
	idx := pathInfo.Var("index")
	sonicIfName := &uriIfName
	keyName := *sonicIfName

	if keyName != "" {
		intfType, _, _ := getIntfTypeByName(keyName)
		intTbl := IntfTypeTblMap[intfType]
		tblName := intTbl.cfgDb.intfTN
		if idx != "" && idx != "0" {
			err_str := "Subinterfaces not supported"
			return result, tlerr.NotSupported(err_str)
		}
		result.dbDataMap = RedisDbSubscribeMap{db.ConfigDB: {tblName: {keyName: {}}}}
	}
	log.Info("Returning Subscribe_intf_ip_addr_xfmr, result:", result)

	result.needCache = true
	result.nOpts = new(notificationOpts)
	result.nOpts.mInterval = 15
	result.nOpts.pType = OnChange
	log.Info("Returning Subscribe_intf_ip_addr_xfmr, result:", result)
	return result, err

}

var Subscribe_routed_vlan_ip_addr_xfmr = func(inParams XfmrSubscInParams) (XfmrSubscOutParams, error) {
	return Subscribe_intf_ip_addr_xfmr(inParams)
}

var DbToYang_intf_routed_vlan_name_xfmr FieldXfmrDbtoYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	var err error
	result := make(map[string]interface{})

	pathInfo := NewPathInfo(inParams.uri)
	ifName := pathInfo.Var("name")

	log.Info("DbToYang_intf_routed_vlan_name_xfmr, interface name ", ifName)
	intfType, _, ierr := getIntfTypeByName(ifName)
	if ierr != nil || IntfTypeVlan != intfType {
		log.Info("DbToYang_intf_routed_vlan_name_xfmr - interface type not IntfTypeVlan")
		return nil, nil
	}
	/* Return only if vlan is routed by checking VLAN_INTERFACE table */
	d1 := inParams.dbs[db.ConfigDB]
	keyPattern := db.Key{Comp: []string{ifName, "*"}}
	Keys, _ := d1.GetKeysPattern(&db.TableSpec{Name: VLAN_INTERFACE_TN}, keyPattern)
	if len(Keys) == 0 {
		return nil, nil
	}
	result["vlan"] = ifName
	return result, err
}

var YangToDb_intf_routed_vlan_name_xfmr FieldXfmrYangToDb = func(inParams XfmrParams) (map[string]string, error) {
	/* No action required for any set request */
	log.Info("YangToDb_intf_routed_vlan_name_xfmr.")
	return nil, nil
}

func routedVlanAddrEffectivePath(inParams XfmrParams) string {
	uri := inParams.requestUri
	if uri == "" {
		uri = inParams.uri
	}
	path := NewPathInfo(uri).YangPath
	if path == "" {
		path, _ = getYangPathFromUri(uri)
	} else {
		path, _ = getYangPathFromUri(path)
	}
	return path
}

func routedVlanAddrIsListPath(path string) bool {
	p := strings.TrimSuffix(path, "/")
	if strings.HasSuffix(p, "/addresses/address") {
		return false
	}
	return strings.HasSuffix(p, "/addresses")
}

func routedVlanAddrPathFamily(path string) string {
	if strings.Contains(path, "/ipv6/") || strings.Contains(path, ":ipv6/") {
		return "ipv6"
	}
	if strings.Contains(path, "/ipv4/") || strings.Contains(path, ":ipv4/") {
		return "ipv4"
	}
	return ""
}

func routedVlanAddrSuffixIsIPv4(ipPref string) bool {
	ipB, _, err := parseCIDR(ipPref)
	if err != nil {
		return strings.Contains(ipPref, ".") && !strings.Contains(ipPref, ":")
	}
	return validIPv4(ipB.String())
}

func routedVlanWantKeysFromVlanMap(vlanIntfmap map[string]map[string]db.Value, tblName, ifName, family string) map[string]bool {
	want := make(map[string]bool)
	if vlanIntfmap == nil || vlanIntfmap[tblName] == nil {
		return want
	}
	for k := range vlanIntfmap[tblName] {
		if k == ifName || !strings.HasPrefix(k, ifName+"|") {
			continue
		}
		suffix := strings.TrimPrefix(k, ifName+"|")
		if family == "ipv4" && !routedVlanAddrSuffixIsIPv4(suffix) {
			continue
		}
		if family == "ipv6" && routedVlanAddrSuffixIsIPv4(suffix) {
			continue
		}
		want[k] = true
	}
	return want
}

func routedVlanPreserveAddrsFromDB(inParams XfmrParams, ifName, tblName, cfgTbl string,
	vlanIntfmap map[string]map[string]db.Value, preserveFamily string) {
	ipv4 := preserveFamily == "ipv4"
	ipv6 := preserveFamily == "ipv6"
	if preserveFamily == "" {
		return
	}
	ipMap, _ := getIntfIpByName(inParams.d, cfgTbl, ifName, ipv4, ipv6, "")
	for suffix := range ipMap {
		key := ifName + "|" + suffix
		if _, ok := vlanIntfmap[tblName]; !ok {
			vlanIntfmap[tblName] = make(map[string]db.Value)
		}
		if _, exists := vlanIntfmap[tblName][key]; exists {
			continue
		}
		vlanIntfmap[tblName][key] = db.Value{Field: map[string]string{"NULL": "NULL"}}
	}
}

func routedVlanAddrIsAddressPath(path string) bool {
	return strings.HasSuffix(path, "/ipv4/addresses/address") ||
		strings.HasSuffix(path, "/ipv6/addresses/address") ||
		strings.HasSuffix(path, "/openconfig-if-ip:ipv4/addresses/address") ||
		strings.HasSuffix(path, "/openconfig-if-ip:ipv6/addresses/address")
}

func routedVlanAddrPathIsIPv4(path string) bool {
	return routedVlanAddrPathFamily(path) == "ipv4"
}

func routedVlanAddrIsConfigPath(path string) bool {
	return strings.HasSuffix(path, "/config") ||
		strings.HasSuffix(path, "/ip") ||
		strings.HasSuffix(path, "/prefix-length")
}

func routedVlanDesiredAddrKeys(ifName string, vlanIntfObj *ocbinds.OpenconfigInterfaces_Interfaces_Interface_RoutedVlan, wantIpv4, wantIpv6 bool) map[string]bool {
	want := make(map[string]bool)
	if vlanIntfObj == nil {
		return want
	}
	if wantIpv4 && vlanIntfObj.Ipv4 != nil && vlanIntfObj.Ipv4.Addresses != nil {
		for ocIP, addr := range vlanIntfObj.Ipv4.Addresses.Address {
			if addr == nil || addr.Config == nil || addr.Config.PrefixLength == nil {
				continue
			}
			host := ocIP
			if addr.Config.Ip != nil {
				host = *addr.Config.Ip
			}
			want[intf_intf_tbl_key_gen(ifName, host, int(*addr.Config.PrefixLength), "|")] = true
		}
	}
	if wantIpv6 && vlanIntfObj.Ipv6 != nil && vlanIntfObj.Ipv6.Addresses != nil {
		for ocIP, addr := range vlanIntfObj.Ipv6.Addresses.Address {
			if addr == nil || addr.Config == nil || addr.Config.PrefixLength == nil {
				continue
			}
			host := ocIP
			if addr.Config.Ip != nil {
				host = *addr.Config.Ip
			}
			want[intf_intf_tbl_key_gen(ifName, host, int(*addr.Config.PrefixLength), "|")] = true
		}
	}
	return want
}

func routedVlanIpAddrApplyReplace(inParams XfmrParams, ifName, tblName, cfgTbl string,
	vlanIntfObj *ocbinds.OpenconfigInterfaces_Interfaces_Interface_RoutedVlan, vlanIntfmap map[string]map[string]db.Value,
	targetPath, targetIP string) error {
	if inParams.oper != REPLACE {
		return nil
	}

	isListOp := routedVlanAddrIsListPath(targetPath)
	isAddrOp := routedVlanAddrIsAddressPath(targetPath) && targetIP != ""
	isConfigOp := routedVlanAddrIsConfigPath(targetPath)

	if !isListOp && !isAddrOp && !isConfigOp {
		return tlerr.NotSupportedError{
			Format: fmt.Sprintf("Operation %v not supported on path %s for routed-vlan addresses", inParams.oper, targetPath),
		}
	}

	keysToDelete := make(map[string]db.Value)

	if isListOp {
		family := routedVlanAddrPathFamily(targetPath)
		wantIpv4 := family == "ipv4"
		wantIpv6 := family == "ipv6"
		want := routedVlanWantKeysFromVlanMap(vlanIntfmap, tblName, ifName, family)
		if len(want) == 0 {
			want = routedVlanDesiredAddrKeys(ifName, vlanIntfObj, wantIpv4, wantIpv6)
		}
		ipMap, err := getIntfIpByName(inParams.d, cfgTbl, ifName, wantIpv4, wantIpv6, "")
		if err != nil {
			return err
		}
		for suffix := range ipMap {
			fullKey := ifName + "|" + suffix
			if !want[fullKey] {
				keysToDelete[fullKey] = db.Value{}
			}
		}
	} else if isAddrOp {
		ipv4 := routedVlanAddrPathIsIPv4(targetPath)
		ipv6 := !ipv4
		hasAddr := false
		if ipv4 && vlanIntfObj.Ipv4 != nil && vlanIntfObj.Ipv4.Addresses != nil {
			hasAddr = vlanIntfObj.Ipv4.Addresses.Address[targetIP] != nil
		} else if ipv6 && vlanIntfObj.Ipv6 != nil && vlanIntfObj.Ipv6.Addresses != nil {
			hasAddr = vlanIntfObj.Ipv6.Addresses.Address[targetIP] != nil
		}
		if !hasAddr {
			ipMap, err := getIntfIpByName(inParams.d, cfgTbl, ifName, ipv4, ipv6, targetIP)
			if err != nil {
				return err
			}
			for suffix := range ipMap {
				keysToDelete[ifName+"|"+suffix] = db.Value{}
			}
		}
	}

	if len(keysToDelete) == 0 {
		return nil
	}
	subOpMap := map[db.DBNum]map[string]map[string]db.Value{
		db.ConfigDB: {
			tblName: keysToDelete,
		},
	}
	routedVlanMergeSubOpData(subOpMap, DELETE, inParams)
	return nil
}

// routedVlanMergeSubOpData merges subOpMap (CONFIG_DB entries) into the sub-operation
// data of inParams for the given operation, keeping any entries already present.
func routedVlanMergeSubOpData(subOpMap map[db.DBNum]map[string]map[string]db.Value, oper Operation, inParams XfmrParams) {
	if len(subOpMap[db.ConfigDB]) == 0 {
		return
	}
	if inParams.subOpDataMap[oper] == nil {
		inParams.subOpDataMap[oper] = &subOpMap
		return
	}
	if (*inParams.subOpDataMap[oper])[db.ConfigDB] == nil {
		(*inParams.subOpDataMap[oper])[db.ConfigDB] = make(map[string]map[string]db.Value)
	}
	mapCopy((*inParams.subOpDataMap[oper])[db.ConfigDB], subOpMap[db.ConfigDB])
}

var YangToDb_routed_vlan_ip_addr_xfmr SubTreeXfmrYangToDb = func(inParams XfmrParams) (map[string]map[string]db.Value, error) {
	var err, oerr error
	subOpMap := make(map[db.DBNum]map[string]map[string]db.Value)
	vlanIntfmap := make(map[string]map[string]db.Value)
	vlanIntfmap_del := make(map[string]map[string]db.Value)
	var value db.Value
	var overlapIP string

	pathInfo := NewPathInfo(inParams.uri)
	ifName := pathInfo.Var("name")
	intfType, _, ierr := getIntfTypeByName(ifName)

	intfsObj := getIntfsRoot(inParams.ygRoot)
	if intfsObj == nil || len(intfsObj.Interface) < 1 {
		if log.V(3) {
			log.Info("YangToDb_routed_vlan_ip_addr_xfmr : IntfsObj/interface list is empty.")
		}
		return vlanIntfmap, errors.New("IntfsObj/Interface is not specified")
	}

	if ifName == "" {
		errStr := "Interface KEY not present"
		if log.V(3) {
			log.Info("YangToDb_routed_vlan_ip_addr_xfmr: " + errStr)
		}
		return vlanIntfmap, errors.New(errStr)
	}

	if intfType == IntfTypeUnset || ierr != nil {
		errStr := "Invalid interface type IntfTypeUnset"
		if log.V(3) {
			log.Info("YangToDb_routed_vlan_ip_addr_xfmr: " + errStr)
		}
		return vlanIntfmap, errors.New(errStr)
	}

	if IntfTypeVlan != intfType {
		return vlanIntfmap, nil
	}

	if _, ok := intfsObj.Interface[ifName]; !ok {
		errStr := "Interface entry not found in Ygot tree, ifname: " + ifName
		if log.V(3) {
			log.Info("YangToDb_routed_vlan_ip_addr_xfmr: " + errStr)
		}
		return vlanIntfmap, errors.New(errStr)
	}

	/* Set invokeCRUSubtreeOnce flag to invoke subtree once */
	if inParams.invokeCRUSubtreeOnce != nil {
		*inParams.invokeCRUSubtreeOnce = true
	}

	intTbl := IntfTypeTblMap[intfType]
	tblName, _ := getIntfTableNameByDBId(intTbl, inParams.curDb)
	log.Info("YangToDb_routed_vlan_ip_addr_xfmr: tblName: ", tblName)
	intfObj := intfsObj.Interface[ifName]

	if intfObj.RoutedVlan == nil {
		// Handling the scenario for Interface instance delete at interfaces/interface[name] level or subinterfaces container level
		if inParams.oper == DELETE {
			if log.V(3) {
				log.Info("YangToDb_routed_vlan_ip_addr_xfmr: Top level Interface instance delete or routed-vlan container delete for Interface: ", ifName)
			}
			return routed_vlan_ip_addr_del(inParams.d, ifName, tblName, nil)
		}
		errStr := "routed-vlan node doesn't exist"
		if log.V(3) {
			log.Info("YangToDb_routed_vlan_ip_xfmr : " + errStr)
		}
		err = tlerr.InvalidArgsError{Format: errStr}
		return vlanIntfmap, err
	}

	vlanIntfObj := intfObj.RoutedVlan
	if inParams.oper == DELETE {
		return routed_vlan_ip_addr_del(inParams.d, ifName, tblName, vlanIntfObj)
	}

	targetPath := routedVlanAddrEffectivePath(inParams)
	addrFamily := routedVlanAddrPathFamily(targetPath)
	listReplace := inParams.oper == REPLACE && routedVlanAddrIsListPath(targetPath)
	processIpv4 := vlanIntfObj.Ipv4 != nil && vlanIntfObj.Ipv4.Addresses != nil &&
		(!listReplace || addrFamily == "ipv4")
	processIpv6 := vlanIntfObj.Ipv6 != nil && vlanIntfObj.Ipv6.Addresses != nil &&
		(!listReplace || addrFamily == "ipv6")

	entry, dbErr := inParams.d.GetEntry(&db.TableSpec{Name: intTbl.cfgDb.intfTN}, db.Key{Comp: []string{ifName}})
	if dbErr != nil || !entry.IsPopulated() {
		ifdb := make(map[string]string)
		ifdb["NULL"] = "NULL"
		value := db.Value{Field: ifdb}
		if _, ok := vlanIntfmap[tblName]; !ok {
			vlanIntfmap[tblName] = make(map[string]db.Value)
		}
		vlanIntfmap[tblName][ifName] = value

	}

	if processIpv4 {
		for ip := range vlanIntfObj.Ipv4.Addresses.Address {
			addr := vlanIntfObj.Ipv4.Addresses.Address[ip]
			if addr.Config != nil {
				if addr.Config.Ip == nil {
					addr.Config.Ip = new(string)
					*addr.Config.Ip = ip
				}
				log.Info("Ip:=", *addr.Config.Ip)
				if addr.Config.PrefixLength == nil {
					log.Warning("Prefix Length empty!")
					errStr := "Prefix Length not present"
					err = tlerr.InvalidArgsError{Format: errStr}
					return vlanIntfmap, err
				}
				if log.V(3) {
					log.Info("prefix:=", *addr.Config.PrefixLength)
				}

				ipStr, _ := getNormalizedIpStr(*addr.Config.Ip)
				ipPref := ipStr + "/" + strconv.Itoa(int(*addr.Config.PrefixLength))
				/* Check for IP overlap */
				overlapIP, oerr = validateIpOverlap(inParams.d, ifName, ipPref, tblName, true)

				m := make(map[string]string)
				intf_key := intf_intf_tbl_key_gen(ifName, *addr.Config.Ip, int(*addr.Config.PrefixLength), "|")
				m["NULL"] = "NULL"
				value := db.Value{Field: m}
				if _, ok := vlanIntfmap[tblName]; !ok {
					vlanIntfmap[tblName] = make(map[string]db.Value)
				}
				vlanIntfmap[tblName][intf_key] = value
				log.Info("tblName :", tblName, " intf_key: ", intf_key, " data : ", value)
			}
		}
	}
	if processIpv6 {
		for ip := range vlanIntfObj.Ipv6.Addresses.Address {
			addr := vlanIntfObj.Ipv6.Addresses.Address[ip]
			if addr.Config != nil {
				if addr.Config.Ip == nil {
					addr.Config.Ip = new(string)
					*addr.Config.Ip = ip
				}
				log.Info("Ipv6 IP:=", *addr.Config.Ip)
				if addr.Config.PrefixLength == nil {
					log.Warning("Prefix Length empty!")
					errStr := "Prefix Length not present"
					err = tlerr.InvalidArgsError{Format: errStr}
					return vlanIntfmap, err
				}
				if log.V(3) {
					log.Info("Ipv6 prefix:=", *addr.Config.PrefixLength)
				}
				/* Check for IPv6 overlap */
				ipStr, _ := getNormalizedIpStr(*addr.Config.Ip)
				ipPref := ipStr + "/" + strconv.Itoa(int(*addr.Config.PrefixLength))
				overlapIP, oerr = validateIpOverlap(inParams.d, ifName, ipPref, tblName, true)

				m := make(map[string]string)

				intf_key := intf_intf_tbl_key_gen(ifName, *addr.Config.Ip, int(*addr.Config.PrefixLength), "|")
				m["NULL"] = "NULL"
				value := db.Value{Field: m}
				if _, ok := vlanIntfmap[tblName]; !ok {
					vlanIntfmap[tblName] = make(map[string]db.Value)
				}
				vlanIntfmap[tblName][intf_key] = value
				log.Info("tblName :", tblName, " intf_key: ", intf_key, " data : ", value)
			}
		}
	}

	if oerr != nil {
		if overlapIP == "" {
			log.Warning(oerr)
			return nil, tlerr.InvalidArgsError{Format: oerr.Error()}
		} else {
			vlanIntfmap_del[tblName] = make(map[string]db.Value)
			key := ifName + "|" + overlapIP
			vlanIntfmap_del[tblName][key] = value
			subOpMap[db.ConfigDB] = vlanIntfmap_del
			log.Info("subOpMap: ", subOpMap)
			inParams.subOpDataMap[DELETE] = &subOpMap
		}
	}

	if listReplace {
		if addrFamily == "ipv4" {
			routedVlanPreserveAddrsFromDB(inParams, ifName, tblName, intTbl.cfgDb.intfTN, vlanIntfmap, "ipv6")
		} else if addrFamily == "ipv6" {
			routedVlanPreserveAddrsFromDB(inParams, ifName, tblName, intTbl.cfgDb.intfTN, vlanIntfmap, "ipv4")
		}
	}

	targetIP := NewPathInfo(inParams.requestUri).Var("ip")
	if targetIP == "" {
		targetIP = pathInfo.Var("ip")
	}
	if err := routedVlanIpAddrApplyReplace(inParams, ifName, tblName, intTbl.cfgDb.intfTN, vlanIntfObj, vlanIntfmap, targetPath, targetIP); err != nil {
		return vlanIntfmap, err
	}

	if log.V(3) {
		log.Info("YangToDb_routed_vlan_ip_addr_xfmr: vlanIntfmap : ", vlanIntfmap)
	}
	return vlanIntfmap, err
}

func handleVlanIntfIPGetByTargetURI(inParams XfmrParams, targetUriPath string, ifName string, intfObj *ocbinds.OpenconfigInterfaces_Interfaces_Interface) error {
	var err error

	pathInfo := NewPathInfo(inParams.uri)
	ipAddr := pathInfo.Var("ip")
	intfType, _, ierr := getIntfTypeByName(ifName)
	if intfType == IntfTypeUnset || ierr != nil {
		errStr := "Invalid interface type IntfTypeUnset"
		if log.V(3) {
			log.Info("handleVlanIntfIPGetByTargetURI: " + errStr)
		}
		return errors.New(errStr)
	}
	intTbl := IntfTypeTblMap[intfType]

	var ipMap map[string]db.Value

	if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-vlan:routed-vlan/openconfig-if-ip:ipv4/addresses/address/config") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/routed-vlan/ipv4/addresses/address/config") {
		ipMap, err = getIntfIpByName(inParams.dbs[db.ConfigDB], intTbl.cfgDb.intfTN, ifName, true, false, ipAddr)
		if err == nil {
			if log.V(3) {
				log.Info("handleVlanIntfIPGetByTargetURI: ipv4 config ipMap - : ", ipMap)
			}
			convertRoutedVlanIpMapToOC(ipMap, intfObj, false, ipAddr)
		}
	} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-vlan:routed-vlan/openconfig-if-ip:ipv6/addresses/address/config") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/routed-vlan/ipv6/addresses/address/config") {
		ipMap, err = getIntfIpByName(inParams.dbs[db.ConfigDB], intTbl.cfgDb.intfTN, ifName, false, true, ipAddr)
		if err == nil {
			if log.V(3) {
				log.Info("handleVlanIntfIPGetByTargetURI: ipv6 config ipMap - : ", ipMap)
			}
			convertRoutedVlanIpMapToOC(ipMap, intfObj, false, ipAddr)
		}
	} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-vlan:routed-vlan/openconfig-if-ip:ipv4/addresses/address/state") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/routed-vlan/ipv4/addresses/address/state") {
		ipMap, err = getIntfIpByName(inParams.dbs[db.ApplDB], intTbl.appDb.intfTN, ifName, true, false, ipAddr)
		if err == nil {
			if log.V(3) {
				log.Info("handleVlanIntfIPGetByTargetURI: ipv4 state ipMap - : ", ipMap)
			}
			convertRoutedVlanIpMapToOC(ipMap, intfObj, true, ipAddr)
		}
	} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-vlan:routed-vlan/openconfig-if-ip:ipv6/addresses/address/state") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/routed-vlan/ipv6/addresses/address/state") {
		ipMap, err = getIntfIpByName(inParams.dbs[db.ApplDB], intTbl.appDb.intfTN, ifName, false, true, ipAddr)
		if err == nil {
			if log.V(3) {
				log.Info("handleVlanIntfIPGetByTargetURI: ipv6 state ipMap - : ", ipMap)
			}
			convertRoutedVlanIpMapToOC(ipMap, intfObj, true, ipAddr)
		}
	} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-vlan:routed-vlan/openconfig-if-ip:ipv4/addresses") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/routed-vlan/ipv4/addresses") {
		ipMap, err = getIntfIpByName(inParams.dbs[db.ConfigDB], intTbl.cfgDb.intfTN, ifName, true, false, ipAddr)
		if err == nil {
			if log.V(3) {
				log.Info("handleVlanIntfIPGetByTargetURI: ipv4 config ipMap - : ", ipMap)
			}
			convertRoutedVlanIpMapToOC(ipMap, intfObj, false, ipAddr)
		}
		ipMap, err = getIntfIpByName(inParams.dbs[db.ApplDB], intTbl.appDb.intfTN, ifName, true, false, ipAddr)
		if err == nil {
			if log.V(3) {
				log.Info("handleVlanIntfIPGetByTargetURI: ipv4 state ipMap - : ", ipMap)
			}
			convertRoutedVlanIpMapToOC(ipMap, intfObj, true, ipAddr)
		}
	} else if strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-vlan:routed-vlan/openconfig-if-ip:ipv6/addresses") ||
		strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/routed-vlan/ipv6/addresses") {
		ipMap, err = getIntfIpByName(inParams.dbs[db.ConfigDB], intTbl.cfgDb.intfTN, ifName, false, true, ipAddr)
		if err == nil {
			if log.V(3) {
				log.Info("handleVlanIntfIPGetByTargetURI: ipv6 config ipMap - : ", ipMap)
			}
			convertRoutedVlanIpMapToOC(ipMap, intfObj, false, ipAddr)
		}
		ipMap, err = getIntfIpByName(inParams.dbs[db.ApplDB], intTbl.appDb.intfTN, ifName, false, true, ipAddr)
		if err == nil {
			if log.V(3) {
				log.Info("handleVlanIntfIPGetByTargetURI: ipv6 state ipMap - : ", ipMap)
			}
			convertRoutedVlanIpMapToOC(ipMap, intfObj, true, ipAddr)
		}
	}
	return err
}

var DbToYangPath_intf_ip_path_xfmr PathXfmrDbToYangFunc = func(params XfmrDbToYgPathParams) error {
	ifRoot := "/openconfig-interfaces:interfaces/interface"
	subIf := ifRoot + "/subinterfaces/subinterface"
	routedVlan := ifRoot + "/openconfig-vlan:routed-vlan"
	dbKey := ""

	log.Info("DbToYangPath_intf_ip_path_xfmr: params: ", params)

	uiName := &params.tblKeyComp[0]
	ifParts := strings.Split(*uiName, ".")

	params.ygPathKeys[ifRoot+"/name"] = ifParts[0]

	if params.tblName == "INTERFACE" || params.tblName == "VLAN_INTERFACE" ||
		params.tblName == "INTF_TABLE" || params.tblName == "PORTCHANNEL_INTERFACE" {

		addrPath := "/openconfig-if-ip:ipv4/addresses/address/ip"

		/* For APPL_DB IPv6 case, addr is split [fe80  56bf 64ff feba 3bc0/64] instead of
		   [fe80::56bf:64ff:feba:3bc0/64]
		   Handle this case
		*/
		dbKey = strings.Join(params.tblKeyComp[1:], ":")

		if len(params.tblKeyComp) > 2 || strings.Contains(dbKey, ":") {
			addrPath = "/openconfig-if-ip:ipv6/addresses/address/ip"
		}

		ipKey := strings.Split(dbKey, "/")

		if strings.HasPrefix(params.tblKeyComp[0], "Vlan") {
			params.ygPathKeys[routedVlan+addrPath] = ipKey[0]
		} else {
			if len(ifParts) > 1 {
				err_str := "Subinterfaces not supported"
				return tlerr.NotSupported(err_str)
			} else {
				params.ygPathKeys[subIf+"/index"] = "0"
			}
			params.ygPathKeys[subIf+addrPath] = ipKey[0]
		}
	}

	log.Infof("DbToYangPath_intf_ip_path_xfmr:  tblName:%v dbKey:[%v] params.ygPathKeys: %v", params.tblName, dbKey, params.ygPathKeys)
	return nil
}

// YangToDb_subintf_ipv6_tbl_key_xfmr is a YangToDB Key transformer for IPv6 config.
var YangToDb_subintf_ipv6_tbl_key_xfmr KeyXfmrYangToDb = func(inParams XfmrParams) (string, error) {
	if log.V(3) {
		log.Info("Entering YangToDb_subintf_ipv6_tbl_key_xfmr")
	}

	var err error
	var inst_key string
	pathInfo := NewPathInfo(inParams.uri)
	ifName := pathInfo.Var("name")

	if log.V(3) {
		log.Info("inParams.requestUri: ", inParams.requestUri)
	}
	inst_key = ifName
	log.Info("Exiting YangToDb_subintf_ipv6_tbl_key_xfmr, key ", inst_key)
	return inst_key, err
}

// DbToYang_subintf_ipv6_tbl_key_xfmr is a DbToYang key transformer for IPv6 config.
var DbToYang_subintf_ipv6_tbl_key_xfmr KeyXfmrDbToYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	if log.V(3) {
		log.Info("Entering DbToYang_subintf_ipv6_tbl_key_xfmr")
	}

	rmap := make(map[string]interface{})
	return rmap, nil
}

// YangToDb_ipv6_enabled_xfmr is a YangToDB Field transformer for IPv6 config "enabled".
var YangToDb_ipv6_enabled_xfmr FieldXfmrYangToDb = func(inParams XfmrParams) (map[string]string, error) {
	if log.V(3) {
		log.Info("Entering YangToDb_ipv6_enabled_xfmr")
	}
	var err error
	res_map := make(map[string]string)
	pathInfo := NewPathInfo(inParams.uri)
	ifUIName := pathInfo.Var("name")

	intfType, _, ierr := getIntfTypeByName(ifUIName)
	if ierr != nil || intfType == IntfTypeUnset {
		return res_map, errors.New("YangToDb_ipv6_enabled_xfmr, Error: Unsupported Interface: " + ifUIName)
	}

	if ifUIName == "" {
		errStr := "Interface KEY not present"
		log.Info("YangToDb_ipv6_enabled_xfmr: " + errStr)
		return res_map, errors.New(errStr)
	}

	if inParams.param == nil {
		return res_map, err
	}

	// Vlan Interface (routed-vlan) contains only one Key "ifname"
	// For all other interfaces (subinterfaces/subintfaces) will have 2 keys "ifname" & "subintf-index"
	if len(pathInfo.Vars) < 2 && intfType != IntfTypeVlan {
		return res_map, errors.New("YangToDb_ipv6_enabled_xfmr, Error: Invalid Key length")
	}

	if log.V(3) {
		log.Info("YangToDb_ipv6_enabled_xfmr, inParams.key: ", inParams.key)
	}

	ifName := &ifUIName

	intTbl := IntfTypeTblMap[intfType]
	tblName := intTbl.cfgDb.intfTN
	ipMap, _ := getIntfIpByName(inParams.d, tblName, *ifName, true, true, "")
	var enStr string
	subOpMap := make(map[db.DBNum]map[string]map[string]db.Value)
	subOpTblMap := make(map[string]map[string]db.Value)
	field_map := make(map[string]db.Value)
	res_values := db.Value{Field: map[string]string{}}
	IntfMap := make(map[string]string)

	enabled, _ := inParams.param.(*bool)
	if *enabled {
		enStr = "enable"
	} else {
		enStr = "disable"
	}

	IntfMapObj, err := inParams.d.GetEntry(&db.TableSpec{Name: tblName}, db.Key{Comp: []string{*ifName}})
	if err == nil || IntfMapObj.IsPopulated() {
		IntfMap = IntfMapObj.Field
	}
	val, fieldExists := IntfMap["ipv6_use_link_local_only"]
	if fieldExists && val == enStr {
		// Check if already set to required value
		log.Info("IPv6 is already %s.", enStr)
		return nil, nil
	}

	res_map["ipv6_use_link_local_only"] = enStr
	if log.V(3) {
		log.Info("YangToDb_ipv6_enabled_xfmr, res_map: ", res_map)
	}

	if enStr == "disable" {

		if len(IntfMap) == 0 {
			return nil, nil
		}

		keys := make([]string, 0, len(IntfMap))
		for k := range IntfMap {
			keys = append(keys, k)
		}
		check_keys := []string{"NULL", "ipv6_use_link_local_only"}
		sort.Strings(keys)
		/* Delete interface from interface table if disabling IPv6 and no other interface attributes/ip
		   else remove ipv6_use_link_local_only field */
		if !((reflect.DeepEqual(keys, check_keys) || reflect.DeepEqual(keys, check_keys[1:])) && len(ipMap) == 0) {
			//Checking if field entry exists
			if !fieldExists {
				//Nothing to delete
				return nil, nil
			}
			log.Info("YangToDb_ipv6_enabled_xfmr, deleting ipv6_use_link_local_only field")
			//Delete field entry
			(&res_values).Set("ipv6_use_link_local_only", enStr)
		}
		field_map[*ifName] = res_values
		subOpTblMap[tblName] = field_map
		subOpMap[db.ConfigDB] = subOpTblMap
		inParams.subOpDataMap[DELETE] = &subOpMap
		if log.V(3) {
			log.Info("YangToDb_ipv6_enabled_xfmr, subOpMap: ", subOpMap)
		}
		return nil, nil
	}
	return res_map, nil
}

// DbToYang_ipv6_enabled_xfmr is a DbToYang Field transformer for IPv6 config "enabled". */
var DbToYang_ipv6_enabled_xfmr FieldXfmrDbtoYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	if log.V(3) {
		log.Info("Entering DbToYang_ipv6_enabled_xfmr")
	}
	res_map := make(map[string]interface{})

	if log.V(3) {
		log.Info("DbToYang_ipv6_enabled_xfmr, inParams.key ", inParams.key)
	}
	pathInfo := NewPathInfo(inParams.uri)
	ifName := pathInfo.Var("name")

	ifUIName := &ifName
	log.Info("Interface Name = ", *ifUIName)

	intfType, _, _ := getIntfTypeByName(inParams.key)

	intTbl := IntfTypeTblMap[intfType]
	tblName, _ := getIntfTableNameByDBId(intTbl, inParams.curDb)

	data := (*inParams.dbDataMap)[inParams.curDb]

	res_map["enabled"] = false
	ipv6_status, ok := data[tblName][inParams.key].Field["ipv6_use_link_local_only"]

	if ok && ipv6_status == "enable" {
		res_map["enabled"] = true
	}
	return res_map, nil
}

func getMemTableNameByDBId(intftbl IntfTblData, curDb db.DBNum) (string, error) {

	var tblName string

	switch curDb {
	case db.ConfigDB:
		tblName = intftbl.cfgDb.memberTN
	case db.ApplDB:
		tblName = intftbl.appDb.memberTN
	case db.StateDB:
		tblName = intftbl.stateDb.memberTN
	default:
		tblName = intftbl.cfgDb.memberTN
	}

	return tblName, nil
}

func retrievePortChannelAssociatedWithIntf(inParams *XfmrParams, ifName *string) (*string, error) {
	var err error

	if strings.HasPrefix(*ifName, ETHERNET) {
		intTbl := IntfTypeTblMap[IntfTypePortChannel]
		tblName, _ := getMemTableNameByDBId(intTbl, inParams.curDb)
		var lagStr string

		lagKeys, err := inParams.d.GetKeysByPattern(&db.TableSpec{Name: tblName}, "*"+*ifName)
		/* Find the port-channel the given ifname is part of */
		if err != nil {
			return nil, err
		}
		var flag bool = false
		for i := range lagKeys {
			if *ifName == lagKeys[i].Get(1) {
				flag = true
				lagStr = lagKeys[i].Get(0)
				log.Info("Given interface part of PortChannel: ", lagStr)
				break
			}
		}
		if !flag {
			log.Info("Given Interface not part of any PortChannel")
			return nil, err
		}
		return &lagStr, err
	}
	return nil, err
}

var DbToYang_routed_vlan_ip_addr_xfmr SubTreeXfmrDbToYang = func(inParams XfmrParams) error {
	var err error
	intfsObj := getIntfsRoot(inParams.ygRoot)
	pathInfo := NewPathInfo(inParams.uri)
	intfName := pathInfo.Var("name")
	targetUriPath := pathInfo.YangPath
	log.Info("DbToYang_routed_vlan_ip_addr_xfmr: targetUriPath is ", targetUriPath)

	if !strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/openconfig-vlan:routed-vlan") &&
		!strings.HasPrefix(targetUriPath, "/openconfig-interfaces:interfaces/interface/routed-vlan") {
		err = errors.New("Invalid URI : " + targetUriPath)
		return err
	}

	requestUriPath := (NewPathInfo(inParams.requestUri)).YangPath
	reqPathInfo := NewPathInfo(inParams.requestUri)
	var reqUriIfName string = reqPathInfo.Var("name")

	if requestUriPath == "/openconfig-interfaces:interfaces" || requestUriPath == "/openconfig-interfaces:interfaces/interface" && reqUriIfName == "" {
		// Handle GET request for all vlan interfaces, populate ygot tree for all vlan interfaces in the first subtree invocation
		var invoke_vlan_ip_addr_subtree_once bool
		/* Using txCache to set a flag, in subsequent subtree invocations if flag already set
		   in txcache return immediately as already done populating ygot tree */
		if _, present := inParams.txCache.Load(invoke_vlan_ip_addr_subtree_once); !present {
			inParams.txCache.Store(invoke_vlan_ip_addr_subtree_once, true)
		} else {
			return nil
		}

		err = handleAllVlanIntfIPGet(inParams)
		if err != nil {
			return err
		}

	} else {
		// Handle GET requests for particular interface
		intfObj := getIntfRoutedVlanObject(intfsObj, intfName)
		err = handleVlanIntfIPGetByTargetURI(inParams, targetUriPath, intfName, intfObj)
		if err != nil {
			return err
		}
	}

	return err
}

func getDBValues(inParams XfmrParams, tblName string) (db.Value, error) {
	if tblName == "" {
		return db.Value{Field: map[string]string{}}, errors.New("Invalid inParams or invalid tableName")
	}
	ifName := keyFromInParamsOrUri(inParams, "name")
	prtInst, dbErr := inParams.dbs[inParams.curDb].GetEntry(&db.TableSpec{Name: tblName}, db.Key{Comp: []string{ifName}})
	if dbErr != nil {
		return db.Value{Field: map[string]string{}}, dbErr
	}
	return prtInst, nil
}

func getPortIndex(inParams XfmrParams, funcName string) (string, error) {
	ifName := keyFromInParamsOrUri(inParams, "name")
	intfType, _, ierr := getIntfTypeByName(ifName)
	if intfType == IntfTypeUnset || ierr != nil {
		return "", tlerr.InvalidArgsError{Format: "Invalid interface: " + ifName}
	}
	if intfType != IntfTypeEthernet {
		return "", errors.New("interface type is not IntfTypeEthernet")
	}
	intTbl, ok := IntfTypeTblMap[intfType]
	if !ok {
		log.V(3).Infof("%s type not found : %v", funcName, intfType)
		return "", errors.New("interface type not found.")
	}
	tblName, err := getPortTableNameByDBId(intTbl, inParams.curDb)
	if err != nil {
		log.V(3).Infof("%s table name not found", funcName)
		return "", errors.New("table name not found. Err: " + err.Error())
	}
	prtInst, dbErr := getDBValues(inParams, tblName)
	if dbErr != nil {
		return "", dbErr
	}
	index, ok := prtInst.Field[PORT_INDEX]
	if !ok {
		return "", errors.New(funcName + " index not found in DB")
	}
	return index, nil
}

var sfpTypeToMaxLanesMap = map[string]int{
	"SFP/SFP+/SFP28":                1,
	"QSFP":                          4,
	"QSFP+ or later":                4,
	"QSFP28 or later":               4,
	"OSFP 8X Pluggable Transceiver": 8,
	"QSFP-DD Double Density 8X Pluggable Transceiver": 8,
}

var DbToYang_intf_hardware_port_xfmr FieldXfmrDbtoYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	result := make(map[string]interface{})
	index, err := getPortIndex(inParams, "DbToYang_intf_hardware_port_xfmr")
	if err != nil {
		return nil, err
	}
	result[HARDWARE_PORT] = "1/" + index
	return result, nil
}

var DbToYang_intf_transceiver_xfmr FieldXfmrDbtoYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	index, err := getPortIndex(inParams, "DbToYang_intf_transceiver_xfmr")
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"transceiver": "Ethernet" + index}, nil
}

var DbToYang_intf_physical_channel_xfmr FieldXfmrDbtoYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	ifName := keyFromInParamsOrUri(inParams, "name")
	intfType, _, ierr := getIntfTypeByName(ifName)
	if intfType == IntfTypeUnset || ierr != nil {
		return nil, tlerr.InvalidArgsError{Format: "Invalid interface: " + ifName}
	}
	if intfType != IntfTypeEthernet {
		return nil, errors.New("interface type is not IntfTypeEthernet")
	}
	intTbl, ok := IntfTypeTblMap[intfType]
	if !ok {
		return nil, errors.New("interface type not found.")
	}
	tblName, err := getPortTableNameByDBId(intTbl, inParams.curDb)
	if err != nil {
		return nil, errors.New("table name not found. Err: " + err.Error())
	}
	prtInst, err := getDBValues(inParams, tblName)
	if err != nil {
		return nil, err
	}
	lanes, ok := prtInst.Field["lanes"]
	if !ok {
		return nil, errors.New("DbToYang_intf_physical_channel_xfmr: lanes not found in DB")
	}

	index, err := getPortIndex(inParams, "DbToYang_intf_physical_channel_xfmr")
	if err != nil {
		return nil, err
	}
	xcvrName := "Ethernet" + index
	stateDB := inParams.dbs[db.StateDB]
	xcvrEntry, err := stateDB.GetEntry(&db.TableSpec{Name: "TRANSCEIVER_INFO"}, db.Key{Comp: []string{xcvrName}})
	if err != nil {
		return nil, err
	}
	xcvrType := xcvrEntry.Get("type")
	if xcvrType == "" {
		return nil, errors.New("DbToYang_intf_physical_channel_xfmr: empty transceiver type for physical-channel")
	}
	maxLanes, ok := sfpTypeToMaxLanesMap[xcvrType]
	if !ok {
		return nil, errors.New("DbToYang_intf_physical_channel_xfmr: could not find the max number of lanes for transceiver type " + xcvrType)
	}
	offset, err := platform.ChannelOffset(ifName)
	if err != nil {
		log.Infof("DbToYang_intf_physical_channel_xfmr: Error: %v", err)
		return nil, errors.New("DbToYang_intf_physical_channel_xfmr: could not find the channel offset for " + ifName)
	}

	lanesSplit := strings.Split(lanes, ",")
	channels := make([]uint16, 0, len(lanesSplit))
	for _, str := range lanesSplit {
		val, err := strconv.ParseUint(str, 10, 16)
		if err != nil {
			return nil, errors.New("DbToYang_intf_physical_channel_xfmr: err in strconv")
		}
		channels = append(channels, (uint16(val)-offset)%uint16(maxLanes))
	}
	return map[string]interface{}{"physical-channel": channels}, nil
}

var DbToYangPath_intf_path_xfmr PathXfmrDbToYangFunc = func(inParams XfmrDbToYgPathParams) error {
	rootPath := "/openconfig-interfaces:interfaces/interface"

	log.Info("DbToYangPath_intf_path_xfmr: inParams: ", inParams)

	switch len(inParams.tblKeyComp) {
	case 1:
		inParams.ygPathKeys[rootPath+"/name"] = inParams.tblKeyComp[0]
	default:
		return fmt.Errorf("Invalid tblKeyCom for intf path xmfr:%v", inParams.tblKeyComp)
	}

	log.Info("DbToYangPath_intf_path_xfmr:- params.ygPathKeys: ", inParams.ygPathKeys)

	return nil
}

var YangToDb_pins_if_id_xfmr FieldXfmrYangToDb = func(inParams XfmrParams) (map[string]string, error) {
	pathInfo := NewPathInfo(inParams.uri)
	ifName := pathInfo.Var("name")
	if ifName == "" {
		return nil, errors.New("YangToDb_pins_if_id_xfmr: Interface KEY not present")
	}

	intfType, _, ierr := getIntfTypeByName(ifName)
	if intfType == IntfTypeUnset || ierr != nil {
		return nil, tlerr.InvalidArgsError{Format: "Invalid interface: " + ifName}
	}

	if intfType != IntfTypeEthernet && intfType != IntfTypeCpu && intfType != IntfTypePortChannel {
		return nil, errors.New("YangToDb_pins_if_id_xfmr: interface type " + strconv.Itoa(int(intfType)) + " not supported for Config Id.")
	}

	idVal, ok := inParams.param.(*uint32)
	if !ok {
		return nil, tlerr.InvalidArgsError{Format: "YangToDb_pins_if_id_xfmr: Config Id doesn't exist"}
	}
	log.Info("YangToDb_pins_if_id_xfmr : URI:", inParams.uri, " Id: ", idVal)
	resMap := make(map[string]string)

	resMap["id"] = strconv.FormatUint(uint64(*idVal), 10)
	return resMap, nil
}

var DbToYang_pins_if_id_xfmr FieldXfmrDbtoYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	ifName := keyFromInParamsOrUri(inParams, "name")
	intfType, _, ierr := getIntfTypeByName(ifName)
	if intfType == IntfTypeUnset || ierr != nil {
		return nil, tlerr.InvalidArgsError{Format: "Invalid interface: " + ifName}
	}
	if intfType != IntfTypeEthernet && intfType != IntfTypeCpu && intfType != IntfTypePortChannel {
		return nil, errors.New("DbToYang_pins_if_id_xfmr: interface type " + strconv.Itoa(int(intfType)) + " not supported for Config Id.")
	}

	intTbl, ok := IntfTypeTblMap[intfType]
	if !ok {
		return nil, errors.New("DbToYang_pins_if_id_xfmr: interface type not found " + strconv.Itoa(int(intfType)))
	}

	// Default to P4RT_PORT_ID_TABLE for operational state; fall back to the standard
	// PORT table if the entry is not in ApplDB or for specific interface types,
	// to ensure the ID is retrieved from the primary SWSS state if P4RT data is missing.
	tblName := "P4RT_PORT_ID_TABLE"
	var err error
	if inParams.curDb != db.ApplDB || (intfType != IntfTypeEthernet && intfType != IntfTypePortChannel) {
		tblName, err = getPortTableNameByDBId(intTbl, inParams.curDb)
		if err != nil {
			return nil, errors.New("DbToYang_pins_if_id_xfmr: Port table name not found.")
		}
	}

	prtInst, dbErr := getDBValues(inParams, tblName)
	if dbErr != nil {
		return nil, dbErr
	}

	resMap := make(map[string]interface{})
	if idStr, ok := prtInst.Field["id"]; ok && idStr != "" {
		if idVal, err := strconv.ParseUint(idStr, 10, 32); err == nil {
			resMap["id"] = uint32(idVal)
			return resMap, nil
		}
		return nil, err
	}
	log.Info("DbToYang_pins_if_id_xfmr: Config Id field not found in DB.")
	return nil, tlerr.NotFound("config id field not found in DB.")
}

var DbToYang_intf_cpu_xfmr FieldXfmrDbtoYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	pathInfo := NewPathInfo(inParams.uri)
	name := pathInfo.Var("name")
	if name == "" {
		return nil, errors.New("DbToYang_intf_cpu_xfmr : Interface KEY not present")
	}
	if name == CPU {
		return map[string]interface{}{"cpu": true}, nil
	}
	return map[string]interface{}{}, nil
}

var DbToYang_intf_mgmt_xfmr FieldXfmrDbtoYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	res_map := make(map[string]interface{})
	pathInfo := NewPathInfo(inParams.uri)
	name := pathInfo.Var("name")
	if name == "" {
		errStr := "DbToYang_intf_mgmt_xfmr : Interface KEY not present"
		return res_map, errors.New(errStr)
	}
	if name == CPU {
		res_map["management"] = false
		return res_map, nil
	}
	if strings.HasPrefix(name, "eth") || strings.HasPrefix(name, "mgmt") {
		res_map["management"] = true
		return res_map, nil
	}
	return res_map, nil
}

var DbToYang_intf_oper_status_xfmr FieldXfmrDbtoYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	ifName := keyFromInParamsOrUri(inParams, "name")
	intfType, _, _ := getIntfTypeByName(ifName)

	// Helper to convert enum to string using ygot's ΛMap
	operStatusToString := func(s ocbinds.E_OpenconfigInterfaces_Interfaces_Interface_State_OperStatus) string {
		return ocbinds.E_OpenconfigInterfaces_Interfaces_Interface_State_OperStatus.ΛMap(s)["E_OpenconfigInterfaces_Interfaces_Interface_State_OperStatus"][int64(s)].Name
	}

	switch intfType {
	case IntfTypeUnset:
		return nil, fmt.Errorf("Invalid interface - %s", ifName)
	case IntfTypeCpu:
		return map[string]interface{}{"oper-status": "UP"}, nil
	}

	intTbl := IntfTypeTblMap[intfType]
	dbName := db.ApplDB
	if inParams.dbs[dbName] == nil {
		return nil, errors.New("DbToYang_intf_oper_status_xfmr: ApplDB is not connected")
	}
	tblName := intTbl.appDb.portTN

	entry, dbErr := inParams.dbs[dbName].GetEntry(&db.TableSpec{Name: tblName}, db.Key{Comp: []string{ifName}})
	if dbErr != nil {
		return nil, dbErr
	}

	operStatus, ok := entry.Field[PORT_OPER_STATUS]
	if !ok {
		log.Info("Oper status field not found in DB for interface " + ifName)
		return nil, errors.New("Oper status field not found in DB for interface " + ifName)
	}

	var status ocbinds.E_OpenconfigInterfaces_Interfaces_Interface_State_OperStatus
	switch operStatus {
	case "up":
		status = ocbinds.OpenconfigInterfaces_Interfaces_Interface_State_OperStatus_UP
	case "down":
		status = ocbinds.OpenconfigInterfaces_Interfaces_Interface_State_OperStatus_DOWN
	default:
		status = ocbinds.OpenconfigInterfaces_Interfaces_Interface_State_OperStatus_UNKNOWN
	}
	return map[string]interface{}{"oper-status": operStatusToString(status)}, nil
}

var DbToYang_intf_description_xfmr FieldXfmrDbtoYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	ifName := keyFromInParamsOrUri(inParams, "name")
	intfType, _, ierr := getIntfTypeByName(ifName)
	if intfType == IntfTypeUnset || ierr != nil {
		return nil, tlerr.InvalidArgsError{Format: "Invalid interface: " + ifName}
	}
	intTbl, ok := IntfTypeTblMap[intfType]
	if !ok {
		return nil, errors.New("DbToYang_intf_description_xfmr: interface type not found " + strconv.Itoa(int(intfType)))
	}
	tblName, err := getPortTableNameByDBId(intTbl, inParams.curDb)
	if err != nil {
		return nil, errors.New("DbToYang_intf_description_xfmr table name not found : " + tblName)
	}
	prtInst, dbErr := getDBValues(inParams, tblName)
	if dbErr != nil {
		return nil, dbErr
	}
	result := make(map[string]interface{})
	if result["description"], ok = prtInst.Field["description"]; ok {
		return result, nil
	}
	return nil, tlerr.NotFound("description field not found in DB.")
}

var DbToYang_pins_ifindex_xfmr FieldXfmrDbtoYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	ifName := keyFromInParamsOrUri(inParams, "name")
	intfType, _, ierr := getIntfTypeByName(ifName)
	if intfType == IntfTypeUnset || ierr != nil {
		return nil, tlerr.InvalidArgsError{Format: "Invalid interface: " + ifName}
	}

	intTbl, ok := IntfTypeTblMap[intfType]
	if !ok {
		return nil, errors.New("DbToYang_pins_ifindex_xfmr: interface type not found " + strconv.Itoa(int(intfType)))
	}

	// By default we assume P4RT_PORT_ID_TABLE which is used when reading out state
	// for Ethernet and PortChannels.
	tblName := "P4RT_PORT_ID_TABLE"
	var err error
	if intfType != IntfTypeEthernet && intfType != IntfTypePortChannel && intfType != IntfTypeCpu {
		tblName, err = getPortTableNameByDBId(intTbl, inParams.curDb)
		if err != nil {
			return nil, errors.New("DbToYang_pins_ifindex_xfmr: Port table name not found.")
		}
	}

	prtInst, dbErr := getDBValues(inParams, tblName)
	if dbErr != nil {
		return nil, dbErr
	}

	resMap := make(map[string]interface{})
	idStr, ok := prtInst.Field["id"]
	if !ok || idStr == "" {
		idStr = prtInst.Get("ifindex")
	}
	if idStr != "" {
		idVal, parseErr := strconv.ParseUint(idStr, 10, 32)
		if parseErr == nil {
			resMap["ifindex"] = uint32(idVal)
			return resMap, nil
		}
		return nil, parseErr
	}
	log.Info("DbToYang_pins_ifindex_xfmr: State Id field not found in DB.")
	return nil, tlerr.NotFound("state ifindex field not found in DB.")
}

func sumV4Counters(parent, member *ocbinds.OpenconfigInterfaces_Interfaces_Interface_Subinterfaces_Subinterface_Ipv4_State_Counters) {
	if member.InPkts != nil {
		InPkts := *member.InPkts
		if parent.InPkts != nil {
			InPkts += *parent.InPkts
		}
		parent.InPkts = &InPkts
	}
	if member.OutPkts != nil {
		OutPkts := *member.OutPkts
		if parent.OutPkts != nil {
			OutPkts += *parent.OutPkts
		}
		parent.OutPkts = &OutPkts
	}
}

var DbToYang_intf_ipv4_counters_xfmr SubTreeXfmrDbToYang = func(inParams XfmrParams) error {
	intfsObj := getIntfsRoot(inParams.ygRoot)
	pathInfo := NewPathInfo(inParams.uri)
	ifName := pathInfo.Var("name")

	intfType, _, ierr := getIntfTypeByName(ifName)
	if intfType == IntfTypeUnset || ierr != nil {
		return tlerr.InvalidArgsError{Format: "Invalid interface: " + ifName}
	}
	var intfObj *ocbinds.OpenconfigInterfaces_Interfaces_Interface

	if intfsObj != nil && intfsObj.Interface != nil && len(intfsObj.Interface) > 0 {
		ok := false
		if intfObj, ok = intfsObj.Interface[ifName]; !ok {
			intfObj, _ = intfsObj.NewInterface(ifName)
		}
		ygot.BuildEmptyTree(intfObj)
	} else {
		ygot.BuildEmptyTree(intfsObj)
		intfObj, _ = intfsObj.NewInterface(ifName)
		ygot.BuildEmptyTree(intfObj)
	}

	if _, ok := intfObj.Subinterfaces.Subinterface[uint32(0)]; !ok {
		_, err := intfObj.Subinterfaces.NewSubinterface(uint32(0))
		if err != nil {
			log.Info("DbToYang_intf_ipv4_counters_xfmr: Creation of subinterface subtree failed!")
			return err
		}
	}
	subIntf := intfObj.Subinterfaces.Subinterface[uint32(0)]
	ygot.BuildEmptyTree(subIntf)
	v4_counters := subIntf.Ipv4.State.Counters

	members, err := getMembers(inParams.dbs[db.StateDB], ifName)
	if err != nil {
		return fmt.Errorf("%w; getMembers() for %s failed", err, ifName)
	}

	for _, member := range members {
		var mcounters ocbinds.OpenconfigInterfaces_Interfaces_Interface_Subinterfaces_Subinterface_Ipv4_State_Counters
		if err := populatePortCounters(inParams, member, &mcounters); err != nil {
			log.Warningf("Failed to populate IPv4 counters for member %s (interface %s): %v", member, ifName, err)
			continue
		}
		sumV4Counters(v4_counters, &mcounters)
	}

	return nil
}

// Returns the members of intfName, or a slice of just intfName if it's a singleton
func getMembers(stateDb *db.DB, intfName string) ([]string, error) {
	if !strings.HasPrefix(intfName, PORTCHANNEL) {
		return []string{intfName}, nil
	}
	// Ensure the table name is strictly scoped to the LAG instance
	ts := &db.TableSpec{Name: LAG_MEMBER_TABLE_TN}
	// LAG_MEMBER_TABLE keys are usually "PortChannelName|EthernetName"
	keyPattern := db.Key{Comp: []string{intfName, "*"}}
	memKeys, err := stateDb.GetKeysPattern(ts, keyPattern)
	if err != nil {
		return []string{intfName}, fmt.Errorf("%w; Unable to retrieve member keys for %s", err, intfName)
	}
	var members []string
	for i := range memKeys {
		if len(memKeys[i].Comp) > 1 {
			members = append(members, memKeys[i].Get(1))
		}
	}
	if len(members) == 0 {
		log.Warningf("No members found for LAG %s, falling back to interface name", intfName)
		return []string{intfName}, nil
	}
	return members, nil
}

func sumV6Counters(parent, member *ocbinds.OpenconfigInterfaces_Interfaces_Interface_Subinterfaces_Subinterface_Ipv6_State_Counters) {
	if member.InDiscardedPkts != nil {
		InDiscardedPkts := *member.InDiscardedPkts
		if parent.InDiscardedPkts != nil {
			InDiscardedPkts += *parent.InDiscardedPkts
		}
		parent.InDiscardedPkts = &InDiscardedPkts
	}
	if member.InPkts != nil {
		InPkts := *member.InPkts
		if parent.InPkts != nil {
			InPkts += *parent.InPkts
		}
		parent.InPkts = &InPkts
	}
	if member.OutDiscardedPkts != nil {
		OutDiscardedPkts := *member.OutDiscardedPkts
		if parent.OutDiscardedPkts != nil {
			OutDiscardedPkts += *parent.OutDiscardedPkts
		}
		parent.OutDiscardedPkts = &OutDiscardedPkts
	}
	if member.OutPkts != nil {
		OutPkts := *member.OutPkts
		if parent.OutPkts != nil {
			OutPkts += *parent.OutPkts
		}
		parent.OutPkts = &OutPkts
	}
}

var DbToYang_intf_ipv6_counters_xfmr SubTreeXfmrDbToYang = func(inParams XfmrParams) error {
	intfsObj := getIntfsRoot(inParams.ygRoot)
	pathInfo := NewPathInfo(inParams.uri)
	ifName := pathInfo.Var("name")

	intfType, _, ierr := getIntfTypeByName(ifName)
	if intfType == IntfTypeUnset || ierr != nil {
		return tlerr.InvalidArgsError{Format: "Invalid interface: " + ifName}
	}
	var intfObj *ocbinds.OpenconfigInterfaces_Interfaces_Interface

	if intfsObj != nil && intfsObj.Interface != nil && len(intfsObj.Interface) > 0 {
		ok := false
		if intfObj, ok = intfsObj.Interface[ifName]; !ok {
			intfObj, _ = intfsObj.NewInterface(ifName)
		}
		ygot.BuildEmptyTree(intfObj)
	} else {
		ygot.BuildEmptyTree(intfsObj)
		intfObj, _ = intfsObj.NewInterface(ifName)
		ygot.BuildEmptyTree(intfObj)
	}

	if _, ok := intfObj.Subinterfaces.Subinterface[uint32(0)]; !ok {
		_, err := intfObj.Subinterfaces.NewSubinterface(uint32(0))
		if err != nil {
			log.Info("DbToYang_intf_ipv6_counters_xfmr: Creation of subinterface subtree failed!")
			return err
		}
	}
	subIntf := intfObj.Subinterfaces.Subinterface[uint32(0)]
	ygot.BuildEmptyTree(subIntf)
	v6_counters := subIntf.Ipv6.State.Counters

	members, err := getMembers(inParams.dbs[db.StateDB], ifName)
	if err != nil {
		return fmt.Errorf("%w; getMembers() for %s failed", err, ifName)
	}

	for _, member := range members {
		var mcounters ocbinds.OpenconfigInterfaces_Interfaces_Interface_Subinterfaces_Subinterface_Ipv6_State_Counters
		if err := populatePortCounters(inParams, member, &mcounters); err != nil {
			log.Warningf("Failed to populate IPv6 counters for member %s (interface %s): %v", member, ifName, err)
			continue
		}
		sumV6Counters(v6_counters, &mcounters)
	}

	return nil
}

var DbToYang_intf_eth_mac_address_xfmr FieldXfmrDbtoYang = func(inParams XfmrParams) (map[string]interface{}, error) {
	ifName := keyFromInParamsOrUri(inParams, "name")
	intfType, _, _ := getIntfTypeByName(ifName)
	if intfType == IntfTypeUnset {
		return nil, tlerr.InvalidArgsError{Format: "Invalid interface: " + ifName}
	}
	intTbl, ok := IntfTypeTblMap[intfType]
	if !ok {
		return nil, errors.New("DbToYang_intf_eth_mac_address_xfmr: interface type not found.")
	}
	tblName, err := getPortTableNameByDBId(intTbl, inParams.curDb)
	if err != nil {
		return nil, errors.New("DbToYang_intf_eth_mac_address_xfmr: table name not found.")
	}
	prtInst, err := getDBValues(inParams, tblName)
	if err != nil {
		return nil, tlerr.New(err.Error())
	}

	resMap := make(map[string]interface{})
	if macAddr, ok := prtInst.Field[PORT_MAC_ADDR]; ok {
		resMap[PORT_MAC_ADDR] = macAddr
		return resMap, nil
	}

	/* According to the yang specification, if mac address is not specified
	for an interface, the corresponding operational state leaf is expected to
	show the system-assigned MAC address. This is returned here if the backend
	has not set this default value for the state path. */
	entry, err := inParams.dbs[db.ConfigDB].GetEntry(&db.TableSpec{Name: "DEVICE_METADATA"}, db.Key{Comp: []string{"localhost"}})
	if err != nil {
		return nil, fmt.Errorf("Unable to fetch DEVICE_METADATA|localhost entry from ConfigDB. Error: %w", err)
	}
	if entry.IsPopulated() && entry.Has("mac") {
		resMap[PORT_MAC_ADDR] = entry.Field["mac"]
		return resMap, nil
	}
	log.Info("mac-address field not found in DB")
	return nil, errors.New("mac-address field not found in DB")
}
