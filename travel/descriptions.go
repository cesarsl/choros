package travel

import (
	"strings"

	"github.com/tabularium-orbis/choros/internal/textfold"
)

// PlugDescription returns the plug description in English, Portuguese or
// Spanish. Only the primary language subtag is used (pt-BR and pt_PT both
// select Portuguese). Unknown languages and plug types return false.
func PlugDescription(plug PlugType, loc string) (string, bool) {
	key := normalizePlug(plug)
	lang := strings.TrimSpace(loc)
	if i := strings.IndexAny(lang, "-_"); i >= 0 {
		lang = lang[:i]
	}
	switch textfold.LowerASCII(lang) {
	case "en":
		info, ok := plugDetail(key)
		return info.Description, ok
	case "pt":
		desc, ok := portuguesePlugDescription(key)
		return desc, ok
	case "es":
		desc, ok := spanishPlugDescription(key)
		return desc, ok
	default:
		return "", false
	}
}

func portuguesePlugDescription(plug PlugType) (string, bool) {
	switch plug {
	case PlugA:
		return "Dois pinos chatos paralelos conduzem a corrente. Na versão polarizada, um deles é mais largo.", true
	case PlugB:
		return "Além dos dois pinos chatos paralelos, há um pino de terra redondo e mais comprido.", true
	case PlugC:
		return "O Europlug tem dois pinos redondos e não possui contato de terra.", true
	case PlugD:
		return "Três pinos redondos formam um triângulo. O pino de terra é mais grosso que os outros dois.", true
	case PlugE:
		return "Dois pinos redondos conduzem a corrente. Um contato na face do plugue recebe o pino de terra da tomada.", true
	case PlugF:
		return "O plugue Schuko tem dois pinos redondos e contatos de terra nas bordas.", true
	case PlugG:
		return "Três pinos retangulares formam um triângulo. O plugue tem um fusível interno.", true
	case PlugH:
		return "Os modelos atuais têm três pinos redondos. Os antigos usavam pinos chatos dispostos em Y.", true
	case PlugI:
		return "Dois pinos chatos ficam inclinados um em direção ao outro. Os modelos com aterramento têm um terceiro pino vertical, mais largo na versão australiana de 15 A.", true
	case PlugJ:
		return "O pino de terra fica mais afastado da linha dos dois pinos redondos do que no tipo N. Por isso, o plugue J não encaixa na tomada N. A tomada J também aceita o Europlug do tipo C.", true
	case PlugK:
		return "Abaixo dos dois pinos redondos há um pino de terra com uma face plana.", true
	case PlugL:
		return "Três pinos redondos ficam alinhados, com o terra no centro. Na versão de 16 A, os pinos são mais grossos e mais espaçados.", true
	case PlugM:
		return "Os três pinos redondos formam um triângulo como no tipo D, mas são maiores e mais espaçados.", true
	case PlugN:
		return "O pino de terra fica mais próximo da linha dos outros dois pinos do que no tipo J. No Brasil, a espessura dos pinos difere entre as versões de 10 A e 20 A.", true
	case PlugO:
		return "Três pinos redondos de mesmo diâmetro formam um triângulo. Os dois pinos de alimentação têm isolamento na base.", true
	default:
		return "", false
	}
}

func spanishPlugDescription(plug PlugType) (string, bool) {
	switch plug {
	case PlugA:
		return "Dos clavijas planas y paralelas conducen la corriente. En la versión polarizada, una es más ancha.", true
	case PlugB:
		return "Además de dos clavijas planas y paralelas, hay una clavija de tierra redonda y más larga.", true
	case PlugC:
		return "El Europlug tiene dos clavijas redondas y carece de contacto de tierra.", true
	case PlugD:
		return "Tres clavijas redondas forman un triángulo. La de tierra es más gruesa que las otras dos.", true
	case PlugE:
		return "Dos clavijas redondas conducen la corriente. Un contacto en la cara del enchufe recibe la espiga de tierra de la toma.", true
	case PlugF:
		return "El enchufe Schuko tiene dos clavijas redondas y contactos de tierra en los bordes.", true
	case PlugG:
		return "Tres clavijas rectangulares forman un triángulo. El enchufe incorpora un fusible.", true
	case PlugH:
		return "Los modelos actuales tienen tres clavijas redondas. Los antiguos utilizaban clavijas planas dispuestas en Y.", true
	case PlugI:
		return "Dos clavijas planas se inclinan una hacia la otra. Los modelos con tierra añaden una clavija vertical, más ancha en la versión australiana de 15 A.", true
	case PlugJ:
		return "La clavija de tierra está más alejada de la línea de las dos clavijas redondas que en el tipo N. Por eso el enchufe J no encaja en una toma N. Las tomas J también admiten el Europlug de tipo C.", true
	case PlugK:
		return "Debajo de las dos clavijas redondas hay una clavija de tierra con una cara plana.", true
	case PlugL:
		return "Tres clavijas redondas están alineadas, con la de tierra en el centro. En la versión de 16 A son más gruesas y están más separadas.", true
	case PlugM:
		return "Las tres clavijas redondas forman un triángulo como en el tipo D, pero son más grandes y están más separadas.", true
	case PlugN:
		return "La clavija de tierra está más cerca de la línea de las otras dos que en el tipo J. En Brasil, las versiones de 10 A y 20 A se distinguen por el grosor de las clavijas.", true
	case PlugO:
		return "Tres clavijas redondas del mismo diámetro forman un triángulo. Las dos de alimentación tienen aislamiento en la base.", true
	default:
		return "", false
	}
}
