package domain

import "testing"

func TestValidateRectangular(t *testing.T){
    if err := ValidateRectangular(Matrix{{1,2},{3}}); err == nil {
        t.Fatalf("se esperaba error por no rectangular")
    }
}
