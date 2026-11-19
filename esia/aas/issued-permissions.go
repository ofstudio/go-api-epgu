package aas

import (
	"encoding/json"
	"time"
)

// PermissionStatus - статус согласия пользователя в ЕСИА.
type PermissionStatus string

const (
	PermissionStatusActive  PermissionStatus = "A" // Согласие выдано
	PermissionStatusWaiting PermissionStatus = "W" // Согласие ожидает подтверждения
	PermissionStatusRevoked PermissionStatus = "D" // Согласие отозвано
)

// IssuedPermission - согласие пользователя, возвращаемое [Client.GetIssuedPermissions].
// Подробнее см. «Методические рекомендации по интеграции с REST API Цифрового профиля»,
// версия 1.71, раздел 4.2.3.
type IssuedPermission struct {
	Id                int64                   // Уникальный номер согласия пользователя
	PersonId          int64                   // Идентификатор пользователя
	SubjOid           int64                   // Идентификатор субъекта согласия (API v2)
	KidId             *int64                  // Идентификатор несовершеннолетнего, если передан
	KidInfo           *IssuedPermissionKid    // Сведения о несовершеннолетнем, если переданы
	OrgId             int64                   // Идентификатор организации
	OrgShortName      string                  // Сокращенное наименование организации
	Ogrn              string                  // ОГРН организации
	OrgAddress        string                  // Адрес организации
	ResponsibleObject string                  // Ответственный объект
	PermissionId      int64                   // Уникальный номер типа согласия
	Sysname           string                  // Мнемоника типа согласия
	Name              string                  // Наименование типа согласия
	Description       string                  // Описание типа согласия
	Status            PermissionStatus        // Текущий статус согласия
	IssuedOn          *time.Time              // Дата выдачи (UTC), если передана
	ExpiredOn         *time.Time              // Дата окончания действия (UTC), если передана
	CreatedOn         time.Time               // Дата создания (UTC)
	UpdatedOn         time.Time               // Дата обновления (UTC)
	SessionId         string                  // Идентификатор сессии
	SignatureId       string                  // Идентификатор подписи
	SignatureStatus   string                  // Статус подписи
	Scopes            []IssuedPermissionScope // Области доступа
	Purposes          []IssuedPermissionItem  // Цели согласия
	Actions           []IssuedPermissionItem  // Действия с данными
}

// IssuedPermissionKid - сведения о несовершеннолетнем, на данные которого выдано согласие.
type IssuedPermissionKid struct {
	KidFullname  string    // Фамилия, имя и отчество
	KidBirthdate time.Time // Дата рождения (UTC)
}

// IssuedPermissionScope - область доступа в согласии пользователя.
type IssuedPermissionScope struct {
	Sysname     string // Мнемоника области доступа
	Name        string // Наименование области доступа
	Description string // Описание области доступа
	OrgGroup    string // Наименование ведомства
}

// IssuedPermissionItem - цель согласия или действие с данными пользователя.
type IssuedPermissionItem struct {
	Sysname string // Мнемоника цели или действия
	Name    string // Наименование цели или действия
}

// Коллекции в ответе ЕСИА содержат данные в поле elements.
type permissionElements[T any] struct {
	Elements []T `json:"elements"`
}

// Простые поля читаются в IssuedPermission напрямую. Для дат и коллекций
// формат JSON отличается от представления в результате метода.
type issuedPermissionResponse struct {
	IssuedPermission
	CreatedOn permissionTime  `json:"createdOn"`
	UpdatedOn permissionTime  `json:"updatedOn"`
	IssuedOn  *permissionTime `json:"issuedOn"`
	ExpiredOn *permissionTime `json:"expiredOn"`
	KidInfo   *struct {
		KidFullname  string         `json:"kidFullname"`
		KidBirthdate permissionTime `json:"kidBirthdate"`
	} `json:"kidInfo"`
	Scopes   permissionElements[IssuedPermissionScope] `json:"scopes"`
	Purposes permissionElements[IssuedPermissionItem]  `json:"purposes"`
	Actions  permissionElements[IssuedPermissionItem]  `json:"actions"`
}

func (r *issuedPermissionResponse) permission() IssuedPermission {
	p := r.IssuedPermission
	p.CreatedOn = time.Time(r.CreatedOn)
	p.UpdatedOn = time.Time(r.UpdatedOn)
	p.IssuedOn = (*time.Time)(r.IssuedOn)
	p.ExpiredOn = (*time.Time)(r.ExpiredOn)
	if r.KidInfo != nil {
		p.KidInfo = &IssuedPermissionKid{
			KidFullname:  r.KidInfo.KidFullname,
			KidBirthdate: time.Time(r.KidInfo.KidBirthdate),
		}
	}
	p.Scopes = r.Scopes.Elements
	p.Purposes = r.Purposes.Elements
	p.Actions = r.Actions.Elements
	return p
}

// ЕСИА передает даты целым числом секунд Unix.
type permissionTime time.Time

func (t *permissionTime) UnmarshalJSON(data []byte) error {
	var seconds *int64
	if err := json.Unmarshal(data, &seconds); err != nil {
		return err
	}
	if seconds != nil {
		*t = permissionTime(time.Unix(*seconds, 0).UTC())
	}
	return nil
}
