//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package item

import "fmt"

type Recipe struct {
	Width  int32
	Height int32

	Ingredients []Stack

	Result Stack
}

func (r Recipe) Shaped() bool {
	return r.Width > 0 && r.Height > 0
}

const (
	IDPlanks        = 5
	IDLog           = 17
	IDCobblestone   = 4
	IDCraftingBench = 58
	IDChest         = 54
	IDFurnace       = 61
	IDStick         = 280
	IDTorch         = 50
	IDCoal          = 263

	IDWoodSword   = 268
	IDWoodShovel  = 269
	IDWoodPickaxe = 270
	IDWoodAxe     = 271

	IDIronSword   = 267
	IDIronShovel  = 256
	IDIronPickaxe = 257
	IDIronAxe     = 258

	IDStoneSword   = 272
	IDStoneShovel  = 273
	IDStonePickaxe = 274
	IDStoneAxe     = 275
)

func Recipes() []Recipe {
	return craftingRecipes
}

func ValidateRecipes() []string {
	var problems []string

	for i, r := range craftingRecipes {
		if r.Shaped() && len(r.Ingredients) != int(r.Width*r.Height) {
			problems = append(problems, fmt.Sprintf(
				"рецепт %d (результат %d): сетка %dx%d, а ингредиентов %d",
				i, r.Result.ID, r.Width, r.Height, len(r.Ingredients),
			))
		}

		for _, ing := range r.Ingredients {
			if ing.ID > 0 && ing.Count <= 0 {
				problems = append(problems, fmt.Sprintf(
					"рецепт %d (результат %d): ингредиент %d с нулевым количеством",
					i, r.Result.ID, ing.ID,
				))
			}
		}
	}

	return problems
}

func RecipeByIndex(i int32) (Recipe, bool) {
	if i < 0 || int(i) >= len(craftingRecipes) {
		return Recipe{}, false
	}

	return craftingRecipes[i], true
}
