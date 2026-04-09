// Package types содержит общие типы и ошибки.
package types

import "errors"

// ErrIncorrectUsage - базовая ошибка некорректного использования программы.
var ErrIncorrectUsage = errors.New("")

// ErrInvalidFiles - ошибка открытия файлов.
var ErrInvalidFiles = errors.Join(
	errors.New("возникли проблемы при открытии следующих файлов: "), ErrIncorrectUsage)

// ErrNoFoundFile - ошибка отсутствия файла.
var ErrNoFoundFile = errors.Join(
	errors.New("не найден файл"), ErrIncorrectUsage)

// ErrInvalidFileFormat - ошибка неверного формата файла.
var ErrInvalidFileFormat = errors.Join(
	errors.New("неверный формат файла"), ErrIncorrectUsage)

// ErrFileAlreadyExists - ошибка существования файла.
var ErrFileAlreadyExists = errors.Join(
	errors.New("файл уже существует"), ErrIncorrectUsage)

// ErrPermissionDirDenied - ошибка доступа к директории.
var ErrPermissionDirDenied = errors.Join(
	errors.New("доступ к директории запрещен"), ErrIncorrectUsage)

// ErrInvalidDateFormat - ошибка неверного формата даты.
var ErrInvalidDateFormat = errors.Join(
	errors.New("неверный формат даты"), ErrIncorrectUsage)
