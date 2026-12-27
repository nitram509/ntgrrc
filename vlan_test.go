package main

import (
	"strings"
	"testing"

	"github.com/corbym/gocrest/is"
	"github.com/corbym/gocrest/then"
)

func TestParseGs308eVlanPage(t *testing.T) {
	page, err := parseGs308eVlanPage(loadTestFile("GS308E", "8021qCf.htm"))

	then.AssertThat(t, err, is.Nil())
	then.AssertThat(t, page.Enabled, is.True())
	then.AssertThat(t, page.Hash, is.EqualTo("8853"))
	then.AssertThat(t, page.VlanNum, is.EqualTo("3"))
	then.AssertThat(t, page.VlanIDs, is.EqualTo([]int{1, 10, 70}))
}

func TestParseGs308eVlanPageDisabled(t *testing.T) {
	html := `<input class="radioStyle" type='radio' value='Enable' name='status' disabled />`

	page, err := parseGs308eVlanPage(html)

	then.AssertThat(t, err, is.Nil())
	then.AssertThat(t, page.Enabled, is.False())
}

func TestParseGs308eMembershipPage(t *testing.T) {
	page, err := parseGs308eMembershipPage(loadTestFile("GS308E", "8021qMembe.htm"))

	then.AssertThat(t, err, is.Nil())
	then.AssertThat(t, page.VlanID, is.EqualTo(1))
	then.AssertThat(t, page.Members, is.EqualTo("11111111"))
	then.AssertThat(t, page.Hash, is.EqualTo("8853"))
}

func TestParseGs308ePvidPage(t *testing.T) {
	page, err := parseGs308ePvidPage(loadTestFile("GS308E", "portPVID.htm"))

	then.AssertThat(t, err, is.Nil())
	then.AssertThat(t, page.Hash, is.EqualTo("8853"))
	then.AssertThat(t, len(page.Pvids), is.EqualTo(8))
	for port := 1; port <= 8; port++ {
		then.AssertThat(t, page.Pvids[port], is.EqualTo(1))
	}
}

func TestBuildGs308eMembershipString(t *testing.T) {
	value, err := buildGs308eMembershipString([]int{1}, []int{2, 3, 4, 5, 6, 7})
	then.AssertThat(t, err, is.Nil())
	then.AssertThat(t, value, is.EqualTo("21111113"))

	value, err = buildGs308eMembershipString(nil, []int{1})
	then.AssertThat(t, err, is.Nil())
	then.AssertThat(t, value, is.EqualTo("13333333"))

	value, err = buildGs308eMembershipString(nil, nil)
	then.AssertThat(t, err, is.Nil())
	then.AssertThat(t, value, is.EqualTo("33333333"))

	_, err = buildGs308eMembershipString([]int{1}, []int{1})
	then.AssertThat(t, err, is.Not(is.Nil()))

	_, err = buildGs308eMembershipString([]int{9}, nil)
	then.AssertThat(t, err, is.Not(is.Nil()))
}

func TestBuildVlanSettingsRows(t *testing.T) {
	settings := VlanSettings{
		Enabled: true,
		Vlans: []VlanSettingEntry{
			{VlanID: 1, Members: "13333333"},
			{VlanID: 10, Members: "21111113"},
			{VlanID: 20, Members: "23333333"},
			{VlanID: 40, Members: "23333333"},
			{VlanID: 70, Members: "23333331"},
		},
		Pvids: map[int]int{
			1: 1, 2: 10, 3: 10, 4: 10, 5: 10, 6: 10, 7: 10, 8: 70,
		},
	}

	rows := buildVlanSettingsRows(settings)

	then.AssertThat(t, len(rows), is.EqualTo(5))
	then.AssertThat(t, strings.Join(rows[0], "|"), is.EqualTo("1|1||2,3,4,5,6,7,8|1"))
	then.AssertThat(t, strings.Join(rows[1], "|"), is.EqualTo("10|2,3,4,5,6,7|1|8|2,3,4,5,6,7"))
	then.AssertThat(t, strings.Join(rows[4], "|"), is.EqualTo("70|8|1|2,3,4,5,6,7|8"))
}
