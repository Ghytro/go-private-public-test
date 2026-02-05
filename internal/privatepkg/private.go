package privatepkg

type PrivateType struct {
	Field1 PrivateFieldType1
	Field2 PrivateFieldType2
}

type PrivateFieldType1 struct {
	Field1 int
}

type PrivateFieldType2 struct {
	Field2 string
}
