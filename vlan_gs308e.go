package main

import (
	"errors"
	"fmt"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

const (
	gs308ePortCount       = 8
	gs308eVlanIDMin       = 1
	gs308eVlanIDMax       = 4094
	gs308eVlanUntagged    = '1'
	gs308eVlanTagged      = '2'
	gs308eVlanNotMember   = '3'
	gs308eVlanStateEnable = "Enable"
)

type VlanSettingEntry struct {
	VlanID  int
	Members string
}

type VlanSettings struct {
	Enabled bool
	Vlans   []VlanSettingEntry
	Pvids   map[int]int
}

type gs308eVlanPage struct {
	Enabled    bool
	VlanIDs    []int
	Hash       string
	VlanNum    string
	HiddenVlan string
}

type gs308eMembershipPage struct {
	VlanID  int
	Members string
	Hash    string
}

type gs308ePvidPage struct {
	Hash  string
	Pvids map[int]int
}

func requestGs308eVlanPage(args *GlobalOptions, host string) (gs308eVlanPage, error) {
	html, err := requestPage(args, host, fmt.Sprintf("http://%s/8021qCf.htm", host))
	if err != nil {
		return gs308eVlanPage{}, err
	}
	if checkIsLoginRequired(html) {
		return gs308eVlanPage{}, errors.New("no content. please, (re-)login first")
	}
	if msg := findGs308eErrorMessage(html); msg != "" {
		return gs308eVlanPage{}, errors.New(msg)
	}
	return parseGs308eVlanPage(html)
}

func parseGs308eVlanPage(html string) (gs308eVlanPage, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return gs308eVlanPage{}, err
	}

	page := gs308eVlanPage{}
	_, page.Enabled = doc.Find("input[name=status][value=Enable]").Attr("checked")
	page.Hash, _ = doc.Find("input#hash").Attr("value")
	page.VlanNum, _ = doc.Find("input[name=vlanNum]").Attr("value")
	page.HiddenVlan, _ = doc.Find("input[name=hiddVlan]").Attr("value")

	doc.Find("input[name^=vlanck]").Each(func(i int, selection *goquery.Selection) {
		value, ok := selection.Attr("value")
		if !ok {
			return
		}
		id, err := strconv.Atoi(strings.TrimSpace(value))
		if err == nil {
			page.VlanIDs = append(page.VlanIDs, id)
		}
	})

	return page, nil
}

func requestGs308eMembershipPage(args *GlobalOptions, host string, vlanID int) (gs308eMembershipPage, error) {
	page, err := getGs308eMembershipPage(args, host)
	if err != nil {
		return gs308eMembershipPage{}, err
	}
	if page.VlanID == vlanID {
		return page, nil
	}
	page, err = switchGs308eMembershipPage(args, host, page, vlanID)
	if err != nil {
		return gs308eMembershipPage{}, err
	}
	if page.VlanID != vlanID {
		return gs308eMembershipPage{}, errors.New(fmt.Sprintf("could not select VLAN %d on membership page", vlanID))
	}
	return page, nil
}

func getGs308eMembershipPage(args *GlobalOptions, host string) (gs308eMembershipPage, error) {
	html, err := requestPage(args, host, fmt.Sprintf("http://%s/8021qMembe.htm", host))
	if err != nil {
		return gs308eMembershipPage{}, err
	}
	if checkIsLoginRequired(html) {
		return gs308eMembershipPage{}, errors.New("no content. please, (re-)login first")
	}
	if msg := findGs308eErrorMessage(html); msg != "" {
		return gs308eMembershipPage{}, errors.New(msg)
	}
	return parseGs308eMembershipPage(html)
}

func switchGs308eMembershipPage(args *GlobalOptions, host string, current gs308eMembershipPage, targetVlanID int) (gs308eMembershipPage, error) {
	form := url.Values{
		"VLAN_ID":    {strconv.Itoa(targetVlanID)},
		"VLAN_ID_HD": {strconv.Itoa(current.VlanID)},
		"hiddenMem":  {current.Members},
		"hash":       {current.Hash},
	}
	result, err := postPage(args, host, fmt.Sprintf("http://%s/8021qMembe.cgi", host), form.Encode())
	if err != nil {
		return gs308eMembershipPage{}, err
	}
	if checkIsLoginRequired(result) {
		return gs308eMembershipPage{}, errors.New("no content. please, (re-)login first")
	}
	if msg := findGs308eErrorMessage(result); msg != "" {
		return gs308eMembershipPage{}, errors.New(msg)
	}
	return parseGs308eMembershipPage(result)
}

func parseGs308eMembershipPage(html string) (gs308eMembershipPage, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return gs308eMembershipPage{}, err
	}

	vlanValue, _ := doc.Find("select#vlanIdOption option[selected]").Attr("value")
	vlanID, err := strconv.Atoi(strings.TrimSpace(vlanValue))
	if err != nil {
		return gs308eMembershipPage{}, errors.New("could not find selected VLAN ID in membership page")
	}
	members, _ := doc.Find("input#hiddenMem").Attr("value")
	if len(members) != gs308ePortCount {
		return gs308eMembershipPage{}, errors.New("could not find VLAN membership data in page")
	}
	hash, _ := doc.Find("input#hash").Attr("value")
	return gs308eMembershipPage{VlanID: vlanID, Members: members, Hash: hash}, nil
}

func requestGs308ePvidPage(args *GlobalOptions, host string) (gs308ePvidPage, error) {
	html, err := requestPage(args, host, fmt.Sprintf("http://%s/portPVID.htm", host))
	if err != nil {
		return gs308ePvidPage{}, err
	}
	if checkIsLoginRequired(html) {
		return gs308ePvidPage{}, errors.New("no content. please, (re-)login first")
	}
	if msg := findGs308eErrorMessage(html); msg != "" {
		return gs308ePvidPage{}, errors.New(msg)
	}
	return parseGs308ePvidPage(html)
}

func parseGs308ePvidPage(html string) (gs308ePvidPage, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return gs308ePvidPage{}, err
	}

	page := gs308ePvidPage{Pvids: make(map[int]int)}
	page.Hash, _ = doc.Find("input#hash").Attr("value")
	doc.Find("tr.portID").Each(func(i int, row *goquery.Selection) {
		cells := row.Find("td")
		if cells.Length() < 3 {
			return
		}
		port := int(parseInt8FromGs308eCell(cells.Eq(1)))
		pvid, err := strconv.Atoi(strings.TrimSpace(cells.Eq(2).Text()))
		if err == nil && port > 0 {
			page.Pvids[port] = pvid
		}
	})
	return page, nil
}

func findGs308eErrorMessage(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return ""
	}
	value, _ := doc.Find("input#err_msg").Attr("value")
	return strings.TrimSpace(value)
}

func requestVlanSettingsGs308E(args *GlobalOptions, host string) (VlanSettings, error) {
	vlanPage, err := requestGs308eVlanPage(args, host)
	if err != nil {
		return VlanSettings{}, err
	}
	pvidPage, err := requestGs308ePvidPage(args, host)
	if err != nil {
		return VlanSettings{}, err
	}

	settings := VlanSettings{
		Enabled: vlanPage.Enabled,
		Pvids:   pvidPage.Pvids,
	}
	vlanIDs := append([]int(nil), vlanPage.VlanIDs...)
	sort.Ints(vlanIDs)
	for _, vlanID := range vlanIDs {
		entry := VlanSettingEntry{VlanID: vlanID}
		if vlanPage.Enabled {
			membershipPage, err := requestGs308eMembershipPage(args, host, vlanID)
			if err != nil {
				return VlanSettings{}, err
			}
			entry.Members = membershipPage.Members
		}
		settings.Vlans = append(settings.Vlans, entry)
	}
	return settings, nil
}

func setVlanStateGs308E(args *GlobalOptions, host string, enabled bool) (bool, error) {
	page, err := requestGs308eVlanPage(args, host)
	if err != nil {
		return false, err
	}
	if page.Enabled == enabled {
		return page.Enabled, nil
	}
	state := "Disable"
	if enabled {
		state = gs308eVlanStateEnable
	}
	form := url.Values{
		"status":     {state},
		"hiddVlan":   {page.HiddenVlan},
		"ADD_VLANID": {""},
		"vlanNum":    {page.VlanNum},
		"hash":       {page.Hash},
		"ACTION":     {""},
	}
	result, err := postPage(args, host, fmt.Sprintf("http://%s/8021qCf.cgi", host), form.Encode())
	if err != nil {
		return false, err
	}
	if checkIsLoginRequired(result) {
		return false, errors.New("no content. please, (re-)login first")
	}
	if msg := findGs308eErrorMessage(result); msg != "" {
		return false, errors.New(msg)
	}
	updatedPage, err := parseGs308eVlanPage(result)
	if err != nil {
		return false, err
	}
	if updatedPage.Enabled != enabled {
		updatedPage, err = requestGs308eVlanPage(args, host)
		if err != nil {
			return false, err
		}
	}
	if updatedPage.Enabled != enabled {
		return false, errors.New(fmt.Sprintf("failed to set 802.1Q VLAN mode to %s", state))
	}
	return updatedPage.Enabled, nil
}

func addVlanGs308E(args *GlobalOptions, host string, vlanID int) error {
	if vlanID < gs308eVlanIDMin || vlanID > gs308eVlanIDMax {
		return errors.New(fmt.Sprintf("VLAN ID %d doesn't fit in range %d..%d", vlanID, gs308eVlanIDMin, gs308eVlanIDMax))
	}
	page, err := requestGs308eVlanPage(args, host)
	if err != nil {
		return err
	}
	if !page.Enabled {
		return errors.New("advanced 802.1Q VLAN mode is disabled; enable it first with: ntgrrc vlan state --state enable")
	}
	if slices.Contains(page.VlanIDs, vlanID) {
		return errors.New(fmt.Sprintf("VLAN %d already exists", vlanID))
	}
	if page.Hash == "" || page.VlanNum == "" {
		return errors.New("could not find VLAN form data in page")
	}
	form := url.Values{
		"status":     {gs308eVlanStateEnable},
		"hiddVlan":   {page.HiddenVlan},
		"ADD_VLANID": {strconv.Itoa(vlanID)},
		"vlanNum":    {page.VlanNum},
		"hash":       {page.Hash},
		"ACTION":     {"Add"},
	}
	result, err := postPage(args, host, fmt.Sprintf("http://%s/8021qCf.cgi", host), form.Encode())
	if err != nil {
		return err
	}
	if checkIsLoginRequired(result) {
		return errors.New("no content. please, (re-)login first")
	}
	if msg := findGs308eErrorMessage(result); msg != "" {
		return errors.New(msg)
	}
	updatedPage, err := parseGs308eVlanPage(result)
	if err != nil {
		return err
	}
	if !slices.Contains(updatedPage.VlanIDs, vlanID) {
		updatedPage, err = requestGs308eVlanPage(args, host)
		if err != nil {
			return err
		}
	}
	if !slices.Contains(updatedPage.VlanIDs, vlanID) {
		return errors.New(fmt.Sprintf("failed to add VLAN %d", vlanID))
	}
	return nil
}

func setVlanMembershipGs308E(args *GlobalOptions, host string, vlanID int, members string) (VlanSettingEntry, error) {
	page, err := requestGs308eVlanPage(args, host)
	if err != nil {
		return VlanSettingEntry{}, err
	}
	if !page.Enabled {
		return VlanSettingEntry{}, errors.New("advanced 802.1Q VLAN mode is disabled; enable it first with: ntgrrc vlan state --state enable")
	}
	if !slices.Contains(page.VlanIDs, vlanID) {
		return VlanSettingEntry{}, errors.New(fmt.Sprintf("VLAN %d does not exist; add it first with: ntgrrc vlan add --vlan-id %d", vlanID, vlanID))
	}
	currentPage, err := requestGs308eMembershipPage(args, host, vlanID)
	if err != nil {
		return VlanSettingEntry{}, err
	}
	form := url.Values{
		"VLAN_ID":    {strconv.Itoa(vlanID)},
		"VLAN_ID_HD": {strconv.Itoa(vlanID)},
		"hiddenMem":  {members},
		"hash":       {currentPage.Hash},
	}
	result, err := postPage(args, host, fmt.Sprintf("http://%s/8021qMembe.cgi", host), form.Encode())
	if err != nil {
		return VlanSettingEntry{}, err
	}
	if checkIsLoginRequired(result) {
		return VlanSettingEntry{}, errors.New("no content. please, (re-)login first")
	}
	if msg := findGs308eErrorMessage(result); msg != "" {
		return VlanSettingEntry{}, errors.New(msg)
	}
	updatedPage, err := parseGs308eMembershipPage(result)
	if err != nil {
		return VlanSettingEntry{}, err
	}
	if updatedPage.VlanID != vlanID || updatedPage.Members != members {
		return VlanSettingEntry{}, errors.New(fmt.Sprintf("VLAN %d membership was not applied", vlanID))
	}
	return VlanSettingEntry{VlanID: vlanID, Members: members}, nil
}

func setPvidGs308E(args *GlobalOptions, host string, ports []int, pvid int) (map[int]int, error) {
	if pvid < gs308eVlanIDMin || pvid > gs308eVlanIDMax {
		return nil, errors.New(fmt.Sprintf("PVID %d doesn't fit in range %d..%d", pvid, gs308eVlanIDMin, gs308eVlanIDMax))
	}
	if err := validateGs308ePorts(ports); err != nil {
		return nil, err
	}
	vlanPage, err := requestGs308eVlanPage(args, host)
	if err != nil {
		return nil, err
	}
	if !vlanPage.Enabled {
		return nil, errors.New("advanced 802.1Q VLAN mode is disabled; enable it first with: ntgrrc vlan state --state enable")
	}
	if !slices.Contains(vlanPage.VlanIDs, pvid) {
		return nil, errors.New(fmt.Sprintf("VLAN %d does not exist; add it first with: ntgrrc vlan add --vlan-id %d", pvid, pvid))
	}
	membershipPage, err := requestGs308eMembershipPage(args, host, pvid)
	if err != nil {
		return nil, err
	}
	for _, port := range ports {
		if membershipPage.Members[port-1] != gs308eVlanUntagged {
			return nil, errors.New(fmt.Sprintf("port %d is not an untagged member of VLAN %d; configure VLAN membership first", port, pvid))
		}
	}
	pvidPage, err := requestGs308ePvidPage(args, host)
	if err != nil {
		return nil, err
	}
	if pvidPage.Hash == "" {
		return nil, errors.New("could not find PVID form data in page")
	}
	form := url.Values{
		"checkALL": {"notchecked"},
		"pvid":     {strconv.Itoa(pvid)},
		"hash":     {pvidPage.Hash},
	}
	for _, port := range ports {
		form.Add(fmt.Sprintf("port%d", port), "checked")
	}
	result, err := postPage(args, host, fmt.Sprintf("http://%s/portPVID.cgi", host), form.Encode())
	if err != nil {
		return nil, err
	}
	if checkIsLoginRequired(result) {
		return nil, errors.New("no content. please, (re-)login first")
	}
	if msg := findGs308eErrorMessage(result); msg != "" {
		return nil, errors.New(msg)
	}
	updatedPage, err := parseGs308ePvidPage(result)
	if err != nil {
		return nil, err
	}
	needsRefetch := false
	for _, port := range ports {
		if updatedPage.Pvids[port] != pvid {
			needsRefetch = true
		}
	}
	if needsRefetch {
		updatedPage, err = requestGs308ePvidPage(args, host)
		if err != nil {
			return nil, err
		}
	}
	updatedPvids := make(map[int]int)
	for _, port := range ports {
		if updatedPage.Pvids[port] != pvid {
			return nil, errors.New(fmt.Sprintf("failed to set PVID %d on port %d", pvid, port))
		}
		updatedPvids[port] = updatedPage.Pvids[port]
	}
	return updatedPvids, nil
}

func validateGs308ePorts(ports []int) error {
	seen := make(map[int]bool)
	for _, port := range ports {
		if port < 1 || port > gs308ePortCount {
			return errors.New(fmt.Sprintf("port %d doesn't fit in range 1..%d", port, gs308ePortCount))
		}
		if seen[port] {
			return errors.New(fmt.Sprintf("port %d is specified more than once", port))
		}
		seen[port] = true
	}
	return nil
}

func buildGs308eMembershipString(taggedPorts []int, untaggedPorts []int) (string, error) {
	if err := validateGs308ePorts(taggedPorts); err != nil {
		return "", err
	}
	if err := validateGs308ePorts(untaggedPorts); err != nil {
		return "", err
	}
	members := make([]byte, gs308ePortCount)
	for i := range members {
		members[i] = gs308eVlanNotMember
	}
	for _, port := range taggedPorts {
		if members[port-1] != gs308eVlanNotMember {
			return "", errors.New(fmt.Sprintf("port %d is specified as both tagged and untagged", port))
		}
		members[port-1] = gs308eVlanTagged
	}
	for _, port := range untaggedPorts {
		if members[port-1] != gs308eVlanNotMember {
			return "", errors.New(fmt.Sprintf("port %d is specified as both tagged and untagged", port))
		}
		members[port-1] = gs308eVlanUntagged
	}
	return string(members), nil
}
