package day1

import (
	"testing"
)

func TestDay1(t *testing.T) {
	input := []int{1, 2, 2, 3, 3, 3, 4, 4, 4, 4, 5, 5, 5, 5, 5, 6, 6, 6, 6, 6, 6, 7, 7, 7, 7, 7, 7, 7, 8, 8, 8, 8, 8, 8, 8, 8, 9, 9, 9, 9, 9, 9, 9, 9, 9}
	maxMultiple := 9 * 8 * 7
	minMultiple := 1 * 2 * 3

	t.Run("Deve ser possível executar o programa", func(t *testing.T) {
		result := Execute(input)

		if len(result) != 2 {
			t.Error("Era esperado que o tamanho do array de retorno do programa day_1 fosse 2")
		}
	})

	t.Run("O programa deve calcular corretamente a multiplação dos maiores multiplos, o resultado deve ser retornado na primeira posição do array de retorno", func(t *testing.T) {
		result := Execute(input)

		if result[0] != maxMultiple {
			t.Errorf("O primeiro resultado do programa deveria ser %d, mas foi retornado %d", maxMultiple, result[0])
		}
	})

	t.Run("O programa deve calcular corretamente a multiplicação dos menores multiplos, o resultado deve ser retornado na segunda posição do arrayu de retorno", func(t *testing.T) {
		result := Execute(input)
		if result[1] != minMultiple {
			t.Errorf("O segudo resultado do programa deveria ser %d, mas foi retornado %d", minMultiple, result[1])
		}
	})
}
