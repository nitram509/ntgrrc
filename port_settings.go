package main

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

type PortCommand struct {
	PortSettingsCommand PortSettingsCommand `cmd:"" name:"settings" help:"show switch port settings" default:"1"`
	PortSetCommand      PortSetCommand      `cmd:"" name:"set" help:"set properties for a port number"`
}

type PortSettingsCommand struct {
	Address string `required:"" help:"the Netgear switch's IP address or host name to connect to" short:"a"`
}

func (port *PortSettingsCommand) Run(args *GlobalOptions) error {
	settings, _, err := requestPortSettings(args, port.Address)
	if err != nil {
		return err
	}
	prettyPrintPortSettings(args.model, args.OutputFormat, settings)
	return nil
}

func requestPortSettings(args *GlobalOptions, host string) (portSettings []PortSetting, hash string, err error) {
	model, _, err := readTokenAndModel2GlobalOptions(args, host)
	if err != nil {
		return portSettings, hash, err
	}

	if isModel308E(model) {
		return requestPortSettingsGs308E(args, host)
	}

	var requestUrl string
	if isModel30x(model) {
		requestUrl = fmt.Sprintf("http://%s/dashboard.cgi", host)
	} else if isModel316(model) {
		requestUrl = fmt.Sprintf("http://%s/iss/specific/dashboard.html", host)
	} else {
		panic("model not supported")
	}

	dashboardData, err := requestPage(args, host, requestUrl)
	if err != nil {
		return portSettings, hash, err
	}

	if checkIsLoginRequired(dashboardData) {
		return portSettings, hash, errors.New("no content. please, (re-)login first")
	}

	hash, err = findHashInHtml(model, strings.NewReader(dashboardData))
	if err != nil {
		return portSettings, hash, err
	}

	portSettings, err = findPortSettingsInHtml(model, strings.NewReader(dashboardData))

	if err != nil {
		return portSettings, hash, err
	}

	return portSettings, hash, err
}

func prettyPrintPortSettings(model NetgearModel, format OutputFormat, settings []PortSetting) {

	var header = []string{"Port ID", "Port Name", "Speed", "Ingress Limit", "Egress Limit", "Flow Control", "Port Status", "Link Speed"}
	var content [][]string

	for _, setting := range settings {
		var row []string
		row = append(row, fmt.Sprintf("%d", setting.Index))
		row = append(row, setting.Name)
		if isModel30x(model) || isModel308E(model) {
			setting.Speed = bidiMapLookup(setting.Speed, portSpeedMap)
		}
		row = append(row, setting.Speed)
		if isModel30x(model) || isModel308E(model) {
			setting.IngressRateLimit = bidiMapLookup(setting.IngressRateLimit, portRateLimitMap)
		}
		row = append(row, setting.IngressRateLimit)
		if isModel30x(model) || isModel308E(model) {
			setting.EgressRateLimit = bidiMapLookup(setting.EgressRateLimit, portRateLimitMap)
		}
		row = append(row, setting.EgressRateLimit)
		if isModel30x(model) || isModel308E(model) {
			setting.FlowControl = bidiMapLookup(setting.FlowControl, portFlowControlMap)
		}
		row = append(row, setting.FlowControl)
		row = append(row, setting.PortStatus)
		row = append(row, setting.LinkSpeed)
		content = append(content, row)
	}
	switch format {
	case MarkdownFormat:
		printMarkdownTable(header, content)
	case JsonFormat:
		printJsonDataTable("port_settings", header, content)
	default:
		panic("not implemented format: " + format)
	}

}

func findPortSettingsInHtml(model NetgearModel, reader io.Reader) ([]PortSetting, error) {
	if isModel30x(model) {
		return findPortSettingsInGs30xEPxHtml(reader)
	}
	if isModel316(model) {
		return findPortSettingsInGs316EPxHtml(reader)
	}
	panic("model not supported")
}

func requestPortSettingsGs308E(args *GlobalOptions, host string) (portSettings []PortSetting, hash string, err error) {
	statusPage, err := requestPage(args, host, fmt.Sprintf("http://%s/status.htm", host))
	if err != nil {
		return nil, "", err
	}
	if checkIsLoginRequired(statusPage) {
		return nil, "", errors.New("no content. please, (re-)login first")
	}
	hash, err = findHashInHtml(GS308E, strings.NewReader(statusPage))
	if err != nil {
		return nil, "", err
	}

	rateLimitPage, err := requestPage(args, host, fmt.Sprintf("http://%s/rateLimit.htm", host))
	if err != nil {
		return nil, "", err
	}
	if checkIsLoginRequired(rateLimitPage) {
		return nil, "", errors.New("no content. please, (re-)login first")
	}

	portSettings, err = findPortSettingsInGs308EHtml(strings.NewReader(statusPage), strings.NewReader(rateLimitPage))
	if err != nil {
		return nil, "", err
	}
	return portSettings, hash, nil
}

func findPortSettingsInGs308EHtml(statusReader io.Reader, rateLimitReader io.Reader) ([]PortSetting, error) {
	ports, err := findPortSettingsInGs308EStatusHtml(statusReader)
	if err != nil {
		return nil, err
	}
	rateLimits, err := findRateLimitsInGs308EHtml(rateLimitReader)
	if err != nil {
		return nil, err
	}
	for i := range ports {
		if limits, ok := rateLimits[ports[i].Index]; ok {
			ports[i].IngressRateLimit = limits[0]
			ports[i].EgressRateLimit = limits[1]
		}
	}
	return ports, nil
}

func findPortSettingsInGs308EStatusHtml(reader io.Reader) (ports []PortSetting, err error) {
	doc, err := goquery.NewDocumentFromReader(reader)
	if err != nil {
		return ports, err
	}

	doc.Find("tr.portID").Each(func(i int, row *goquery.Selection) {
		cells := row.Find("td")
		if cells.Length() < 6 {
			return
		}
		portConfig := PortSetting{}
		portConfig.Index = parseInt8FromGs308eCell(cells.Eq(1))
		portConfig.PortStatus = strings.TrimSpace(cells.Eq(2).Text())
		portConfig.Speed = getGs308eHiddenValue(cells.Eq(3))
		portConfig.LinkSpeed = strings.TrimSpace(cells.Eq(4).Text())
		portConfig.FlowControl = getGs308eHiddenValue(cells.Eq(5))
		ports = append(ports, portConfig)
	})

	return ports, nil
}

func findRateLimitsInGs308EHtml(reader io.Reader) (map[int8][2]string, error) {
	doc, err := goquery.NewDocumentFromReader(reader)
	if err != nil {
		return nil, err
	}

	rateLimits := make(map[int8][2]string)
	doc.Find("tr.portID").Each(func(i int, row *goquery.Selection) {
		cells := row.Find("td")
		if cells.Length() < 4 {
			return
		}
		portIndex := parseInt8FromGs308eCell(cells.Eq(1))
		rateLimits[portIndex] = [2]string{
			getGs308eHiddenValue(cells.Eq(2)),
			getGs308eHiddenValue(cells.Eq(3)),
		}
	})

	return rateLimits, nil
}

func parseInt8FromGs308eCell(cell *goquery.Selection) int8 {
	value := getGs308eHiddenValue(cell)
	if value == "" {
		value = strings.TrimSpace(cell.Text())
	}
	parsed, _ := strconv.ParseInt(value, 10, 8)
	return int8(parsed)
}

func getGs308eHiddenValue(cell *goquery.Selection) string {
	value, _ := cell.Find("input[type=hidden]").First().Attr("value")
	return strings.TrimSpace(value)
}

func findPortSettingsInGs30xEPxHtml(reader io.Reader) (ports []PortSetting, err error) {

	doc, err := goquery.NewDocumentFromReader(reader)
	if err != nil {
		return ports, err
	}

	doc.Find("li.list_item").Each(func(i int, s *goquery.Selection) {
		portCfg := PortSetting{}

		id, _ := s.Find("input[type=hidden].port").Attr("value")
		var id64, _ = strconv.ParseInt(id, 10, 8)
		portCfg.Index = int8(id64)
		portCfg.Name, _ = s.Find("input[type=hidden].portName").Attr("value")
		portCfg.Speed, _ = s.Find("input[type=hidden].Speed").Attr("value")
		portCfg.IngressRateLimit, _ = s.Find("input[type=hidden].ingressRate").Attr("value")
		portCfg.EgressRateLimit, _ = s.Find("input[type=hidden].egressRate").Attr("value")
		portCfg.FlowControl, _ = s.Find("input[type=hidden].flowCtr").Attr("value")
		portCfg.LinkSpeed, _ = s.Find("input[type=hidden].LinkedSpeed").Attr("value")
		portCfg.PortStatus = strings.TrimSpace(s.Find("span.pull-right").Text())
		ports = append(ports, portCfg)
	})

	return ports, nil
}

func findPortSettingsInGs316EPxHtml(reader io.Reader) (ports []PortSetting, err error) {

	doc, err := goquery.NewDocumentFromReader(reader)
	if err != nil {
		return ports, err
	}

	doc.Find("div.dashboard-port-status").Each(func(i int, s *goquery.Selection) {
		s.Find("span.port-number").Each(func(i int, selection *goquery.Selection) {
			ports = append(ports, PortSetting{})
		})

		s.Find("span.port-number").Each(func(i int, selection *goquery.Selection) {
			var id64, _ = strconv.ParseInt(strings.TrimSpace(selection.Text()), 10, 8)
			ports[i].Index = int8(id64)
		})
		s.Find("span.port-name span.name").Each(func(i int, selection *goquery.Selection) {
			ports[i].Name = strings.TrimSpace(selection.Text())
		})
		s.Find("p.speed-text").Each(func(i int, selection *goquery.Selection) {
			ports[i].Speed = strings.TrimSpace(selection.Text())
		})
		s.Find("p.ingress-text").Each(func(i int, selection *goquery.Selection) {
			ports[i].IngressRateLimit = strings.TrimSpace(selection.Text())
		})
		s.Find("p.egress-text").Each(func(i int, selection *goquery.Selection) {
			ports[i].EgressRateLimit = strings.TrimSpace(selection.Text())
		})
		s.Find("p.flow-text").Each(func(i int, selection *goquery.Selection) {
			ports[i].FlowControl = strings.TrimSpace(selection.Text())
		})
		s.Find("span.status-on-port").Each(func(i int, selection *goquery.Selection) {
			ports[i].PortStatus = strings.TrimSpace(selection.Text())
		})
		s.Find("p.link-speed-text").Each(func(i int, selection *goquery.Selection) {
			ports[i].LinkSpeed = strings.TrimSpace(selection.Text())
		})
	})

	return ports, nil
}
