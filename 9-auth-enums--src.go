// Generated file, do not edit!
package goald

type PermissionTypeEnumSource struct {
	IEnumSource
}

func ForEnumPermissionType(srcPath, lastMod string) IEnumSource {
	return &PermissionTypeEnumSource{IEnumSource: NewEnumSource(srcPath, "PermissionType", lastMod)}
}

func (this *PermissionTypeEnumSource) NewEnumValue() IEnum {
	return PermissionType(0)
}

type PrincipalKindEnumSource struct {
	IEnumSource
}

func ForEnumPrincipalKind(srcPath, lastMod string) IEnumSource {
	return &PrincipalKindEnumSource{IEnumSource: NewEnumSource(srcPath, "PrincipalKind", lastMod)}
}

func (this *PrincipalKindEnumSource) NewEnumValue() IEnum {
	return PrincipalKind(0)
}

type PrincipalStatusEnumSource struct {
	IEnumSource
}

func ForEnumPrincipalStatus(srcPath, lastMod string) IEnumSource {
	return &PrincipalStatusEnumSource{IEnumSource: NewEnumSource(srcPath, "PrincipalStatus", lastMod)}
}

func (this *PrincipalStatusEnumSource) NewEnumValue() IEnum {
	return PrincipalStatus(0)
}

type PrincipalLevelEnumSource struct {
	IEnumSource
}

func ForEnumPrincipalLevel(srcPath, lastMod string) IEnumSource {
	return &PrincipalLevelEnumSource{IEnumSource: NewEnumSource(srcPath, "PrincipalLevel", lastMod)}
}

func (this *PrincipalLevelEnumSource) NewEnumValue() IEnum {
	return PrincipalLevel(0)
}
