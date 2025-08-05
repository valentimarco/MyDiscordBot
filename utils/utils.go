package utils

func PanicIfErr(e error) {
	if e != nil {
		panic("Error: " + e.Error())
	}
}
