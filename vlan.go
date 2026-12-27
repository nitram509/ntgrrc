package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

type VlanCommand struct {
	VlanSettingsCommand VlanSettingsCommand `cmd:"" name:"settings" help:"show 802.1Q VLAN configuration and port PVIDs" default:"1"`
	VlanStateCommand    VlanStateCommand    `cmd:"" name:"state" help:"show or set the 802.1Q VLAN state"`
	VlanAddCommand      VlanAddCommand      `cmd:"" name:"add" help:"add a 802.1Q VLAN"`
	VlanSetCommand      VlanSetCommand      `cmd:"" name:"set" help:"set port membership for a 802.1Q VLAN"`
	VlanPvidCommand     VlanPvidCommand     `cmd:"" name:"pvid" help:"set the PVID for one or more ports"`
}

type VlanSettingsCommand struct {
	Address string `required:"" help:"the Netgear switch's IP address or host name to connect to" short:"a"`
}

type VlanStateCommand struct {
	Address string `required:"" help:"the Netgear switch's IP address or host name to connect to" short:"a"`
	State   string `optional:"" help:"802.1Q VLAN state to set ['enable', 'disable']; omit to show current state"`
}

type VlanAddCommand struct {
	Address string `required:"" help:"the Netgear switch's IP address or host name to connect to" short:"a"`
	VlanID  int    `required:"" help:"VLAN ID to add (1-4094)" name:"vlan-id" short:"i"`
}

type VlanSetCommand struct {
	Address  string `required:"" help:"the Netgear switch's IP address or host name to connect to" short:"a"`
	VlanID   int    `required:"" help:"VLAN ID to configure" name:"vlan-id" short:"i"`
	Tagged   []int  `optional:"" help:"ports that are tagged members of the VLAN; ports not listed are removed" name:"tagged" short:"t"`
	Untagged []int  `optional:"" help:"ports that are untagged members of the VLAN; ports not listed are removed" name:"untagged" short:"u"`
}

type VlanPvidCommand struct {
	Address string `required:"" help:"the Netgear switch's IP address or host name to connect to" short:"a"`
	Ports   []int  `required:"" help:"port numbers (starting with 1), use multiple times or comma separated" short:"p" name:"port"`
	Pvid    int    `required:"" help:"VLAN ID to use as PVID" name:"pvid"`
}

func requireGs308eVlanSupport(args *GlobalOptions, host string) error {
	model, _, err := readTokenAndModel2GlobalOptions(args, host)
	if err != nil {
		return err
	}
	if !isModel308E(model) {
		return errors.New(fmt.Sprintf("VLAN configuration is not supported for model %s", model))
	}
	return nil
}

func (cmd *VlanSettingsCommand) Run(args *GlobalOptions) error {
	if err := requireGs308eVlanSupport(args, cmd.Address); err != nil {
		return err
	}
	settings, err := requestVlanSettingsGs308E(args, cmd.Address)
	if err != nil {
		return err
	}
	prettyPrintVlanSettings(args.OutputFormat, settings)
	return nil
}

func (cmd *VlanStateCommand) Run(args *GlobalOptions) error {
	if err := requireGs308eVlanSupport(args, cmd.Address); err != nil {
		return err
	}
	if cmd.State == "" {
		page, err := requestGs308eVlanPage(args, cmd.Address)
		if err != nil {
			return err
		}
		printVlanState(args.OutputFormat, page.Enabled)
		return nil
	}
	desiredState, err := parseVlanStateFlag(cmd.State)
	if err != nil {
		return err
	}
	enabled, err := setVlanStateGs308E(args, cmd.Address, desiredState)
	if err != nil {
		return err
	}
	printVlanState(args.OutputFormat, enabled)
	return nil
}

func (cmd *VlanAddCommand) Run(args *GlobalOptions) error {
	if err := requireGs308eVlanSupport(args, cmd.Address); err != nil {
		return err
	}
	if err := addVlanGs308E(args, cmd.Address, cmd.VlanID); err != nil {
		return err
	}
	printVlanAdded(args.OutputFormat, cmd.VlanID)
	return nil
}

func (cmd *VlanSetCommand) Run(args *GlobalOptions) error {
	if err := requireGs308eVlanSupport(args, cmd.Address); err != nil {
		return err
	}
	members, err := buildGs308eMembershipString(cmd.Tagged, cmd.Untagged)
	if err != nil {
		return err
	}
	entry, err := setVlanMembershipGs308E(args, cmd.Address, cmd.VlanID, members)
	if err != nil {
		return err
	}
	prettyPrintVlanMembership(args.OutputFormat, entry)
	return nil
}

func (cmd *VlanPvidCommand) Run(args *GlobalOptions) error {
	if err := requireGs308eVlanSupport(args, cmd.Address); err != nil {
		return err
	}
	updatedPvids, err := setPvidGs308E(args, cmd.Address, cmd.Ports, cmd.Pvid)
	if err != nil {
		return err
	}
	prettyPrintVlanPvids(args.OutputFormat, cmd.Ports, updatedPvids)
	return nil
}

func parseVlanStateFlag(state string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(state)) {
	case "enable", "enabled":
		return true, nil
	case "disable", "disabled":
		return false, nil
	default:
		return false, errors.New(fmt.Sprintf("invalid 802.1Q state '%s'; use 'enable' or 'disable'", state))
	}
}

func vlanStateText(enabled bool) string {
	if enabled {
		return "Enable"
	}
	return "Disable"
}

func printVlanState(format OutputFormat, enabled bool) {
	text := vlanStateText(enabled)
	switch format {
	case MarkdownFormat:
		fmt.Printf("802.1Q VLAN mode: %s\n", text)
	case JsonFormat:
		fmt.Printf("{\"8021QMode\":\"%s\"}\n", text)
	default:
		panic("not implemented format: " + format)
	}
}

func printVlanAdded(format OutputFormat, vlanID int) {
	switch format {
	case MarkdownFormat:
		fmt.Printf("Added VLAN %d\n", vlanID)
	case JsonFormat:
		fmt.Printf("{\"vlan_added\":\"%d\"}\n", vlanID)
	default:
		panic("not implemented format: " + format)
	}
}

func prettyPrintVlanSettings(format OutputFormat, settings VlanSettings) {
	header := []string{"VLAN ID", "Untagged Ports", "Tagged Ports", "Not Member Ports", "PVID Ports"}
	content := buildVlanSettingsRows(settings)
	switch format {
	case MarkdownFormat:
		fmt.Printf("802.1Q VLAN mode: %s\n", vlanStateText(settings.Enabled))
		printMarkdownTable(header, content)
	case JsonFormat:
		type vlanRow struct {
			VlanID    string `json:"VLAN ID"`
			Untagged  string `json:"Untagged Ports"`
			Tagged    string `json:"Tagged Ports"`
			NotMember string `json:"Not Member Ports"`
			Pvids     string `json:"PVID Ports"`
		}
		rows := make([]vlanRow, 0, len(content))
		for _, row := range content {
			rows = append(rows, vlanRow{
				VlanID:    row[0],
				Untagged:  row[1],
				Tagged:    row[2],
				NotMember: row[3],
				Pvids:     row[4],
			})
		}
		payload := struct {
			Mode  string    `json:"8021QMode"`
			Vlans []vlanRow `json:"vlan_settings"`
		}{
			Mode:  vlanStateText(settings.Enabled),
			Vlans: rows,
		}
		data, err := json.Marshal(payload)
		if err != nil {
			panic(err)
		}
		fmt.Println(string(data))
	default:
		panic("not implemented format: " + format)
	}
}

func buildVlanSettingsRows(settings VlanSettings) [][]string {
	pvidPortsByVlan := make(map[int][]int)
	for port := 1; port <= gs308ePortCount; port++ {
		if pvid, ok := settings.Pvids[port]; ok {
			pvidPortsByVlan[pvid] = append(pvidPortsByVlan[pvid], port)
		}
	}
	rows := make([][]string, 0, len(settings.Vlans))
	for _, vlan := range settings.Vlans {
		rows = append(rows, []string{
			strconv.Itoa(vlan.VlanID),
			formatPortList(portsWithMembership(vlan.Members, gs308eVlanUntagged)),
			formatPortList(portsWithMembership(vlan.Members, gs308eVlanTagged)),
			formatPortList(portsWithMembership(vlan.Members, gs308eVlanNotMember)),
			formatPortList(pvidPortsByVlan[vlan.VlanID]),
		})
	}
	return rows
}

func prettyPrintVlanMembership(format OutputFormat, entry VlanSettingEntry) {
	header := []string{"VLAN ID", "Untagged Ports", "Tagged Ports", "Not Member Ports"}
	content := [][]string{{
		strconv.Itoa(entry.VlanID),
		formatPortList(portsWithMembership(entry.Members, gs308eVlanUntagged)),
		formatPortList(portsWithMembership(entry.Members, gs308eVlanTagged)),
		formatPortList(portsWithMembership(entry.Members, gs308eVlanNotMember)),
	}}
	switch format {
	case MarkdownFormat:
		printMarkdownTable(header, content)
	case JsonFormat:
		printJsonDataTable("vlan_members", header, content)
	default:
		panic("not implemented format: " + format)
	}
}

func prettyPrintVlanPvids(format OutputFormat, ports []int, pvids map[int]int) {
	header := []string{"Port ID", "PVID"}
	sortedPorts := append([]int(nil), ports...)
	sort.Ints(sortedPorts)
	content := make([][]string, 0, len(sortedPorts))
	for _, port := range sortedPorts {
		content = append(content, []string{strconv.Itoa(port), strconv.Itoa(pvids[port])})
	}
	switch format {
	case MarkdownFormat:
		printMarkdownTable(header, content)
	case JsonFormat:
		printJsonDataTable("vlan_pvids", header, content)
	default:
		panic("not implemented format: " + format)
	}
}

func portsWithMembership(members string, wanted byte) []int {
	ports := make([]int, 0)
	for i := 0; i < len(members) && i < gs308ePortCount; i++ {
		if members[i] == wanted {
			ports = append(ports, i+1)
		}
	}
	return ports
}

func formatPortList(ports []int) string {
	parts := make([]string, 0, len(ports))
	for _, port := range ports {
		parts = append(parts, strconv.Itoa(port))
	}
	return strings.Join(parts, ",")
}
