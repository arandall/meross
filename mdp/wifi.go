package mdp

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
)

type WifiNetwork struct {
	SSID       string `json:"ssid"`
	BSSID      string `json:"bssid"`
	Signal     int    `json:"signal"`
	Channel    int    `json:"channel"`
	Encryption int    `json:"encryption"`
	Cipher     int    `json:"cipher"`
	// Used for configuring WIFI network
	Password string `json:"password,omitempty"`
}

func (w *WifiNetwork) UnmarshalJSON(data []byte) error {
	type network WifiNetwork

	var aux network
	err := json.Unmarshal(data, &aux)
	if err != nil {
		return err
	}

	ssid, err := base64.StdEncoding.DecodeString(aux.SSID)
	if err != nil {
		return err
	}
	password, err := base64.StdEncoding.DecodeString(aux.Password)
	if err != nil {
		return err
	}

	*w = WifiNetwork(aux)
	w.SSID = strings.TrimRight(string(ssid), "\x00")
	w.Password = string(password)
	return nil
}

func (w *WifiNetwork) MarshalJSON() ([]byte, error) {
	type network WifiNetwork
	n := network(*w)
	n.SSID = base64.StdEncoding.EncodeToString([]byte(w.SSID))
	n.Password = base64.StdEncoding.EncodeToString([]byte(w.Password))
	return json.Marshal(n)
}

type WifiList struct {
	List []WifiNetwork `json:"wifiList"`
}

// WifiConfig is the payload used when configuring a device with the
// Appliance.Config.Wifi namespace.
type WifiConfig struct {
	Wifi WifiConfigNetwork `json:"wifi"`
}

// WifiConfigNetwork is the Wifi entry sent to the device. Unlike WifiNetwork
// it does not include the signal strength, which is only present in scan
// results and is rejected by some firmware versions when configuring.
type WifiConfigNetwork struct {
	SSID       string `json:"ssid"`
	Password   string `json:"password"`
	BSSID      string `json:"bssid"`
	Channel    int    `json:"channel"`
	Encryption int    `json:"encryption"`
	Cipher     int    `json:"cipher"`
}

// WifiXConfig is the payload used when configuring a device with the
// Appliance.Config.WifiX namespace. This namespace encrypts the password
// rather than base64 encoding it and does not require the network details.
type WifiXConfig struct {
	Wifi WifiXConfigNetwork `json:"wifi"`
}

type WifiXConfigNetwork struct {
	SSID     string `json:"ssid"`
	Password string `json:"password"`
}

const Ability_WifiList = "Appliance.Config.WifiList"
const Ability_ConfigWifi = "Appliance.Config.Wifi"
const Ability_ConfigWifiX = "Appliance.Config.WifiX"

// WifiScan returns a request that can be used to return a []WifiNetwork containing all networks within range of a device.
func WifiScan() *Packet {
	return NewPacket(Ability_WifiList, Method_GET, []byte(`{}`))
}

func SetWifiConfig(wifi *WifiNetwork) (*Packet, error) {
	b, err := json.Marshal(&WifiConfig{Wifi: WifiConfigNetwork{
		SSID:       base64.StdEncoding.EncodeToString([]byte(wifi.SSID)),
		Password:   base64.StdEncoding.EncodeToString([]byte(wifi.Password)),
		BSSID:      wifi.BSSID,
		Channel:    wifi.Channel,
		Encryption: wifi.Encryption,
		Cipher:     wifi.Cipher,
	}})
	if err != nil {
		return nil, err
	}

	return NewPacket(Ability_ConfigWifi, Method_SET, b), nil
}

// SetWifiXConfig creates a request to configure a device using the WifiX
// namespace. The password must already be encrypted with WifiXPassword.
func SetWifiXConfig(ssid, password string) (*Packet, error) {
	b, err := json.Marshal(&WifiXConfig{Wifi: WifiXConfigNetwork{
		SSID:     base64.StdEncoding.EncodeToString([]byte(ssid)),
		Password: password,
	}})
	if err != nil {
		return nil, err
	}

	return NewPacket(Ability_ConfigWifiX, Method_SET, b), nil
}

// WifiXPassword encrypts a plain text wifi password for Appliance.Config.WifiX.
// Newer firmware derives an AES-256 key from md5(type + uuid + mac) and uses
// an all-zero IV with zero padding.
func WifiXPassword(password, devType, uuid, mac string) (string, error) {
	sum := md5.Sum([]byte(devType + uuid + mac))
	key := []byte(fmt.Sprintf("%x", sum))

	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	plaintext := []byte(password)
	padding := aes.BlockSize - len(plaintext)%aes.BlockSize
	plaintext = append(plaintext, make([]byte, padding)...)

	ciphertext := make([]byte, len(plaintext))
	cipher.NewCBCEncrypter(block, []byte("0000000000000000")).CryptBlocks(ciphertext, plaintext)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}
