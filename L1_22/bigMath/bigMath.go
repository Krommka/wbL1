package bigMath

import (
	"fmt"
	"math"
	"math/big"
)

func Add(a int64, b int64) (int, error) {
	res := big.Int{}
	res.Add(big.NewInt(a), big.NewInt(b))
	if res.Cmp(big.NewInt(math.MaxInt64)) > 0 || res.Cmp(big.NewInt(math.MinInt64)) < 0 {
		return 0, fmt.Errorf("int64 overflow. Result is: %s", res.String())
	}
	return int(res.Int64()), nil
}

func Sub(a int64, b int64) (int, error) {
	res := big.Int{}
	res.Sub(big.NewInt(a), big.NewInt(b))
	if res.Cmp(big.NewInt(math.MinInt64)) > 0 || res.Cmp(big.NewInt(math.MinInt64)) < 0 {
		return 0, fmt.Errorf("int64 overflow. Result is: %s", res.String())
	}
	return int(res.Int64()), nil
}

func Mul(a int64, b int64) (int, error) {
	res := big.Int{}
	res.Mul(big.NewInt(a), big.NewInt(b))
	if res.Cmp(big.NewInt(math.MaxInt64)) > 0 || res.Cmp(big.NewInt(math.MinInt64)) < 0 {
		return 0, fmt.Errorf("int64 overflow. Result is: %s", res.String())
	}
	return int(res.Int64()), nil
}

func Div(a int64, b int64) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("divide by zero")
	}
	res := big.Int{}
	res.Div(big.NewInt(a), big.NewInt(b))
	if res.Cmp(big.NewInt(math.MinInt64)) > 0 || res.Cmp(big.NewInt(math.MinInt64)) < 0 {
		return 0, fmt.Errorf("int64 overflow. Result is: %s", res.String())
	}
	return int(res.Int64()), nil
}
