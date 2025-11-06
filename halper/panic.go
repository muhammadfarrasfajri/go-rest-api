package halper

func Panic(err error) {
	if err != nil {
		panic(err)
	}
}