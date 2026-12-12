package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"strings"

	"github.com/arandall/meross/mdp"
)

type scanWifi struct {
	raw bool
}

func (cmd *scanWifi) FlagSet(fs *flag.FlagSet) {
	fs.BoolVar(&cmd.raw, "raw", false, "show raw json")
}

func (cmd *scanWifi) Run(c *client) error {
	resp, err := c.Do(mdp.WifiScan())
	if err != nil {
		return err
	}
	if cmd.raw {
		d, err := json.MarshalIndent(resp.Payload, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(out, string(d))
		return nil
	}

	var wifi mdp.WifiList
	if err := resp.Unmarshal(&wifi); err != nil {
		return err
	}

	if len(wifi.List) < 1 {
		return errors.New("no access points returned")
	}
	for _, ap := range wifi.List {
		fmt.Fprintf(out, "%s (%d%%)\n", ap.SSID, ap.Signal)
		fmt.Fprintf(out, "BSSID: %s\n\n", ap.BSSID)
	}
	return nil
}

type configWifi struct {
	bssid     string
	password  string
	namespace string
	verbose   bool
}

func (cmd *configWifi) FlagSet(fs *flag.FlagSet) {
	fs.StringVar(&cmd.bssid, "bssid", "", "bssid from scan command")
	fs.StringVar(&cmd.password, "password", "", "password to connect to network")
	fs.StringVar(&cmd.namespace, "wifi-namespace", "auto", "wifi namespace: auto, wifi or wifix")
	fs.BoolVar(&cmd.verbose, "verbose", false, "show which namespace was used")
}

func (cmd *configWifi) Run(c *client) error {
	if cmd.bssid == "" {
		return errors.New("-bssid must be set")
	}
	if cmd.password == "" {
		return errors.New("-password must be set")
	}

	namespace := strings.ToLower(cmd.namespace)
	switch namespace {
	case "", "auto":
		namespace = "auto"
	case "wifi", "wifix":
	default:
		return fmt.Errorf("invalid -wifi-namespace %q, expected auto, wifi or wifix", cmd.namespace)
	}

	resp, err := c.Do(mdp.WifiScan())
	if err != nil {
		return err
	}
	var wifi mdp.WifiList
	if err := resp.Unmarshal(&wifi); err != nil {
		return err
	}

	var network *mdp.WifiNetwork
	for i := range wifi.List {
		if bssidEqual(wifi.List[i].BSSID, cmd.bssid) {
			network = &wifi.List[i]
			break
		}
	}
	if network == nil {
		return fmt.Errorf("BSSID %q not found", cmd.bssid)
	}
	network.Password = cmd.password

	useWifiX := namespace == "wifix"
	if namespace == "auto" {
		useWifiX, _ = deviceHasAbility(c, mdp.Ability_ConfigWifiX)
	}

	if useWifiX {
		err := cmd.setWifiX(c, network)
		if err == nil {
			if cmd.verbose {
				fmt.Fprintf(out, "Configured %s using %s\n", network.SSID, mdp.Ability_ConfigWifiX)
			}
			return nil
		}
		if namespace == "wifix" {
			return err
		}
	}

	cfg, err := mdp.SetWifiConfig(network)
	if err != nil {
		return err
	}
	resp, err = c.Do(cfg)
	if err != nil {
		return err
	}
	if err := resp.Ack(); err != nil {
		return err
	}
	if cmd.verbose {
		fmt.Fprintf(out, "Configured %s using %s\n", network.SSID, mdp.Ability_ConfigWifi)
	}
	return nil
}

func (cmd *configWifi) setWifiX(c *client, network *mdp.WifiNetwork) error {
	resp, err := c.Do(mdp.GetSystemAll())
	if err != nil {
		return err
	}
	var sys mdp.SystemAll
	if err := resp.Unmarshal(&sys); err != nil {
		return err
	}
	hw := sys.Info.System.Hardware

	password, err := mdp.WifiXPassword(network.Password, hw.Type, hw.UUID, hw.MAC)
	if err != nil {
		return err
	}
	cfg, err := mdp.SetWifiXConfig(network.SSID, password)
	if err != nil {
		return err
	}
	resp, err = c.Do(cfg)
	if err != nil {
		return err
	}
	return resp.Ack()
}

func deviceHasAbility(c *client, name string) (bool, error) {
	resp, err := c.Do(mdp.GetAbilities())
	if err != nil {
		return false, err
	}
	var ability mdp.DeviceAbility
	if err := resp.Unmarshal(&ability); err != nil {
		return false, err
	}
	for _, a := range ability.Abilities {
		if a == name {
			return true, nil
		}
	}
	return false, nil
}

// bssidEqual compares two BSSIDs allowing for firmware differences in case and
// byte separators (':' on newer firmware, '-' on older firmware).
func bssidEqual(a, b string) bool {
	normalize := func(s string) string {
		s = strings.ToLower(s)
		s = strings.ReplaceAll(s, "-", ":")
		return s
	}
	return normalize(a) == normalize(b)
}
