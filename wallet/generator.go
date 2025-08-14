package wallet

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"

	bip39 "github.com/cosmos/go-bip39"
	sdk "github.com/cosmos/cosmos-sdk/types"
	cryptokeys "github.com/cosmos/cosmos-sdk/crypto/keys/secp256k1"
	"github.com/cosmos/cosmos-sdk/crypto/hd"
)

type WalletInfo struct {
	Mnemonic   string
	Address    string
	PrivateKey string // Hex-encoded private key
}

func init() {
	// Set Bech32 prefix for Sentinel
	config := sdk.GetConfig()
	config.SetBech32PrefixForAccount("sent", "sentpub")
	config.Seal()
}

func GenerateSentinelWallet() (*WalletInfo, error) {
	// Generate mnemonic
	entropy, err := bip39.NewEntropy(256)
	if err != nil {
		return nil, fmt.Errorf("entropy generation error: %w", err)
	}
	mnemonic, err := bip39.NewMnemonic(entropy)
	if err != nil {
		return nil, fmt.Errorf("mnemonic generation error: %w", err)
	}

	return WalletFromMnemonic(mnemonic)
}

func WalletFromMnemonic(mnemonic string) (*WalletInfo, error) {
	hdPath := hd.CreateHDPath(118, 0, 0).String()
	privKeyBytes, err := hd.Secp256k1.Derive()(mnemonic, "", hdPath)
	if err != nil {
		return nil, fmt.Errorf("private key derivation error: %w", err)
	}

	privKey := &cryptokeys.PrivKey{Key: privKeyBytes}
	pubKey := privKey.PubKey()
	address := sdk.AccAddress(pubKey.Address())

	return &WalletInfo{
		Mnemonic:   mnemonic,
		Address:    address.String(),
		PrivateKey: hex.EncodeToString(privKey.Bytes()),
	}, nil
}

func GenerateVanityWallet(ctx context.Context, prefix string, results chan<- *WalletInfo) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
			wallet, err := GenerateSentinelWallet()
			if err != nil {
				continue
			}
			if strings.HasPrefix(wallet.Address, "sent1"+prefix) {
				results <- wallet
				return
			}
		}
	}
}

