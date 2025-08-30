package domain

import (
    "errors"
    "gonum.org/v1/gonum/mat"
)

type Matrix [][]float64

func ValidateRectangular(m Matrix) error {
    if len(m) == 0 || len(m[0]) == 0 { return errors.New("matriz vacía") }
    cols := len(m[0])
    for i := range m {
        if len(m[i]) != cols { return errors.New("no rectangular") }
    }
    return nil
}

func QRDecompose(m Matrix) (Matrix, Matrix, error) {
    if err := ValidateRectangular(m); err != nil { return nil, nil, err }
    r, c := len(m), len(m[0])
    data := make([]float64, 0, r*c)
    for i := 0; i < r; i++ { data = append(data, m[i]...) }
    A := mat.NewDense(r, c, data)

    var qr mat.QR
    qr.Factorize(A)

    var Q mat.Dense
    qr.QTo(&Q)

    var R mat.Dense
    qr.RTo(&R)

    return denseTo2D(&Q), denseTo2D(&R), nil
}

func denseTo2D(d *mat.Dense) Matrix {
    r, c := d.Dims()
    out := make(Matrix, r)
    for i := 0; i < r; i++ {
        row := make([]float64, c)
        for j := 0; j < c; j++ { row[j] = d.At(i,j) }
        out[i] = row
    }
    return out
}
