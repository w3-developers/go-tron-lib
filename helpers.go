package tron

import (
	"encoding/json"
	"errors"
)

func GetTxIDFromSignedTx(signedTx []byte) (string, error) {
	var tx TronTx
	if err := json.Unmarshal(signedTx, &tx); err != nil {
		return "", err
	}

	if tx.TxID == "" {
		return "", errors.New("txID is empty")
	}

	return tx.TxID, nil
}
