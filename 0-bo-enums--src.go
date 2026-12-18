// Generated file, do not edit!
package goald

type PropertyTypeEnumSource struct {
	IEnumSource
}

func ForEnumPropertyType(srcPath, lastMod string) IEnumSource {
	return &PropertyTypeEnumSource{IEnumSource: NewEnumSource(srcPath, "PropertyType", lastMod)}
}

func (this *PropertyTypeEnumSource) NewEnumValue() IEnum {
	return PropertyType(0)
}

type BoStatusEnumSource struct {
	IEnumSource
}

func ForEnumBoStatus(srcPath, lastMod string) IEnumSource {
	return &BoStatusEnumSource{IEnumSource: NewEnumSource(srcPath, "BoStatus", lastMod)}
}

func (this *BoStatusEnumSource) NewEnumValue() IEnum {
	return BoStatus(0)
}
