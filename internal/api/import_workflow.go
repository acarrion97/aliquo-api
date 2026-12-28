package api

import (
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"golang.org/x/text/encoding/charmap"
)

const maxImportFileSize = 25 << 20
const maxImportRequestSize = maxImportFileSize + (1 << 20)

type importRowError struct {
	row     int
	field   string
	code    string
	message string
}

// processImport accepts the CSV again from the signed-in uploader, applies
// community and role authorization, then writes imported units and row errors
// atomically with the final import counts/status.
func (h *handlers) processImport(c *gin.Context) {
	importID, err := strconv.ParseInt(strings.TrimSpace(c.Param("id")), 10, 64)
	if err != nil || importID <= 0 {
		writeError(c, http.StatusBadRequest, "invalid_request", "invalid import id")
		return
	}
	if h.db == nil {
		writeError(c, http.StatusInternalServerError, "database_unavailable", "database is not available")
		return
	}

	ac, ok := h.accessFor(c)
	if !ok {
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxImportRequestSize)
	fileHeader, err := c.FormFile("file")
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "a CSV file is required")
		return
	}
	if fileHeader.Size > maxImportFileSize {
		writeError(c, http.StatusRequestEntityTooLarge, "file_too_large", "import files must be 25 MB or smaller")
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		writeError(c, http.StatusBadRequest, "invalid_request", "could not read import file")
		return
	}
	defer file.Close()
	content, err := io.ReadAll(io.LimitReader(file, maxImportFileSize+1))
	if err != nil || len(content) > maxImportFileSize {
		writeError(c, http.StatusRequestEntityTooLarge, "file_too_large", "import files must be 25 MB or smaller")
		return
	}
	rows, err := readImportCSV(content)
	if err != nil {
		writeError(c, http.StatusUnprocessableEntity, "invalid_csv", err.Error())
		return
	}

	tx, err := h.db.BeginTx(c.Request.Context(), nil)
	if err != nil {
		h.fail(c, "begin import processing", err)
		return
	}
	defer func() { _ = tx.Rollback() }()

	var communityID, attachmentID int64
	var importType, status string
	var rowsAlreadyImported int
	err = tx.QueryRowContext(c.Request.Context(),
		"SELECT comunidad_id, adjunto_id, tipo, estado, filas_ok FROM importaciones WHERE importacion_id = $1 FOR UPDATE", importID,
	).Scan(&communityID, &attachmentID, &importType, &status, &rowsAlreadyImported)
	if errors.Is(err, sql.ErrNoRows) {
		writeError(c, http.StatusNotFound, "not_found", "import not found")
		return
	}
	if err != nil {
		h.fail(c, "load import for processing", err)
		return
	}
	if ac != nil && (!ac.canIn(communityID, "importaciones", "create") || !ac.canIn(communityID, "unidades", "create")) {
		writeError(c, http.StatusForbidden, "forbidden", "you cannot process imports for this community")
		return
	}
	if !strings.EqualFold(importType, "unidades") {
		writeError(c, http.StatusUnprocessableEntity, "unsupported_import_type", "only unit imports are supported")
		return
	}
	if status != "pendiente" && !(status == "error" && rowsAlreadyImported == 0) {
		writeError(c, http.StatusConflict, "invalid_transition", "only pending imports can be processed")
		return
	}
	var expectedChecksum string
	if err := tx.QueryRowContext(c.Request.Context(),
		"SELECT checksum FROM adjuntos WHERE adjunto_id = $1 AND comunidad_id = $2", attachmentID, communityID,
	).Scan(&expectedChecksum); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(c, http.StatusUnprocessableEntity, "invalid_attachment", "import attachment is missing")
			return
		}
		h.fail(c, "load import attachment", err)
		return
	}
	checksum := sha256.Sum256(content)
	if !strings.EqualFold(expectedChecksum, hex.EncodeToString(checksum[:])) {
		writeError(c, http.StatusUnprocessableEntity, "attachment_mismatch", "uploaded file does not match the import attachment")
		return
	}
	if status == "error" {
		if _, err := tx.ExecContext(c.Request.Context(), "DELETE FROM importacion_errores WHERE importacion_id = $1", importID); err != nil {
			h.fail(c, "clear previous import errors", err)
			return
		}
	}

	result := importCSVUnits(c, tx, importID, communityID, rows)
	if result.fatal != nil {
		h.fail(c, "process unit import", result.fatal)
		return
	}
	finalStatus := "completado"
	if result.errorRows > 0 {
		finalStatus = "error"
	}
	if _, err := tx.ExecContext(c.Request.Context(), `
		UPDATE importaciones
		SET filas_total = $1, filas_ok = $2, filas_error = $3, estado = $4, fecha_modificacion = now()
		WHERE importacion_id = $5`, result.total, result.okRows, result.errorRows, finalStatus, importID); err != nil {
		h.fail(c, "update import result", err)
		return
	}
	if err := tx.Commit(); err != nil {
		h.fail(c, "commit import processing", err)
		return
	}

	h.recordAudit(c, entities["importaciones"], "procesar_importacion", importID, map[string]any{
		"comunidad_id": communityID,
		"tipo":         importType,
		"filas_total":  result.total,
		"filas_ok":     result.okRows,
		"filas_error":  result.errorRows,
		"estado":       finalStatus,
	})
	writeJSON(c, http.StatusOK, map[string]any{
		"importacion_id": importID,
		"filas_total":    result.total,
		"filas_ok":       result.okRows,
		"filas_error":    result.errorRows,
		"estado":         finalStatus,
	})
}

type unitImportResult struct {
	total, okRows, errorRows int
	fatal                    error
}

func readImportCSV(content []byte) ([][]string, error) {
	text, err := decodeCSVText(content)
	if err != nil {
		return nil, err
	}
	forcedDelimiter := rune(0)
	firstLine, remainder, hasRemainder := strings.Cut(text, "\n")
	if hasRemainder {
		declaration := strings.TrimSpace(strings.TrimSuffix(firstLine, "\r"))
		if strings.HasPrefix(strings.ToLower(declaration), "sep=") {
			separator := strings.TrimSpace(declaration[4:])
			if len([]rune(separator)) == 1 {
				forcedDelimiter = []rune(separator)[0]
				text = remainder
			}
		}
	}
	reader := csv.NewReader(strings.NewReader(text))
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1
	reader.ReuseRecord = false
	reader.Comma = forcedDelimiter
	if reader.Comma == 0 {
		reader.Comma = detectCSVDelimiter(text)
	}
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("CSV is malformed: %w", err)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("CSV has no header row")
	}
	return rows, nil
}

func decodeCSVText(content []byte) (string, error) {
	if len(content) >= 2 && content[0] == 0xff && content[1] == 0xfe {
		if len(content[2:])%2 != 0 {
			return "", fmt.Errorf("CSV has invalid UTF-16 encoding")
		}
		units := make([]uint16, (len(content)-2)/2)
		for i := range units {
			units[i] = binary.LittleEndian.Uint16(content[2+i*2:])
		}
		return string(utf16.Decode(units)), nil
	}
	if len(content) >= 2 && content[0] == 0xfe && content[1] == 0xff {
		if len(content[2:])%2 != 0 {
			return "", fmt.Errorf("CSV has invalid UTF-16 encoding")
		}
		units := make([]uint16, (len(content)-2)/2)
		for i := range units {
			units[i] = binary.BigEndian.Uint16(content[2+i*2:])
		}
		return string(utf16.Decode(units)), nil
	}
	content = []byte(strings.TrimPrefix(string(content), "\ufeff"))
	if utf8.Valid(content) {
		return string(content), nil
	}
	decoded, err := charmap.Windows1252.NewDecoder().Bytes(content)
	if err != nil {
		return "", fmt.Errorf("CSV text encoding is not supported")
	}
	return string(decoded), nil
}

func detectCSVDelimiter(text string) rune {
	counts := map[rune]int{',': 0, ';': 0, '\t': 0, '|': 0}
	inQuotes := false
	for _, char := range text {
		if char == '"' {
			inQuotes = !inQuotes
			continue
		}
		if char == '\n' && !inQuotes {
			break
		}
		if !inQuotes {
			if _, supported := counts[char]; supported {
				counts[char]++
			}
		}
	}
	best := ','
	for _, delimiter := range []rune{';', '\t', '|'} {
		if counts[delimiter] > counts[best] {
			best = delimiter
		}
	}
	return best
}

func normalizeImportHeader(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	value = strings.NewReplacer(
		"á", "a", "à", "a", "ä", "a", "é", "e", "è", "e", "ë", "e",
		"í", "i", "ì", "i", "ï", "i", "ó", "o", "ò", "o", "ö", "o",
		"ú", "u", "ù", "u", "ü", "u", "ñ", "n",
	).Replace(value)
	var normalized strings.Builder
	separator := false
	for _, char := range value {
		if unicode.IsLetter(char) || unicode.IsDigit(char) {
			if separator && normalized.Len() > 0 {
				normalized.WriteByte('_')
			}
			normalized.WriteRune(char)
			separator = false
		} else {
			separator = true
		}
	}
	return strings.Trim(normalized.String(), "_")
}

var importHeaderAliases = map[string]string{
	"nombre_unidad": "nombre", "nombre_de_unidad": "nombre", "unidad": "nombre",
	"codigo_unidad": "codigo", "codigo_de_unidad": "codigo", "cod": "codigo", "clave": "codigo",
	"tipo_unidad": "tipo", "tipo_de_unidad": "tipo", "clase": "tipo",
	"monto": "monto_base", "alicuota": "monto_base", "cuota_base": "monto_base", "valor_alicuota": "monto_base",
	"monto_de_base": "monto_base", "torre_bloque_unidad": "torre_bloque",
	"torre": "torre_bloque", "bloque": "torre_bloque", "ubicacion": "torre_bloque",
	"status":             "estado",
	"dia_de_vencimiento": "dia_vencimiento", "dia_pago": "dia_vencimiento",
}

func parseImportAmount(raw string) (float64, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.NewReplacer("$", "", "USD", "", "usd", "", " ", "").Replace(raw)
	comma := strings.LastIndex(raw, ",")
	dot := strings.LastIndex(raw, ".")
	switch {
	case comma >= 0 && dot >= 0:
		if comma > dot {
			raw = strings.ReplaceAll(raw, ".", "")
			raw = strings.ReplaceAll(raw, ",", ".")
		} else {
			raw = strings.ReplaceAll(raw, ",", "")
		}
	case comma >= 0:
		if len(raw)-comma-1 == 3 {
			raw = strings.ReplaceAll(raw, ",", "")
		} else {
			raw = strings.ReplaceAll(raw, ",", ".")
		}
	case dot >= 0 && len(raw)-dot-1 == 3:
		raw = strings.ReplaceAll(raw, ".", "")
	}
	return strconv.ParseFloat(raw, 64)
}

func importCSVUnits(c *gin.Context, tx *sql.Tx, importID, communityID int64, rows [][]string) unitImportResult {
	result := unitImportResult{total: max(0, len(rows)-1)}
	headers := make(map[string]int, len(rows[0]))
	for index, header := range rows[0] {
		key := normalizeImportHeader(strings.TrimPrefix(header, "\ufeff"))
		if alias, exists := importHeaderAliases[key]; exists {
			key = alias
		}
		if key != "" {
			headers[key] = index
		}
	}
	required := []string{"nombre", "codigo", "tipo", "monto_base", "torre_bloque", "estado"}
	missing := make([]string, 0)
	for _, key := range required {
		if _, exists := headers[key]; !exists {
			missing = append(missing, key)
		}
	}
	if len(missing) > 0 {
		found := strings.Join(rows[0], ", ")
		for _, field := range missing {
			message := "Falta la columna obligatoria '" + field + "'. Encabezados detectados: " + found
			if err := insertImportError(c, tx, importID, 1, field, "columna_requerida", message); err != nil {
				result.fatal = err
				return result
			}
		}
		result.errorRows = 1
		return result
	}

	for rowIndex, row := range rows[1:] {
		rowNumber := rowIndex + 2
		if len(row) == 1 && strings.TrimSpace(row[0]) == "" {
			result.total--
			continue
		}
		rowErrors := validateUnitRow(headers, len(rows[0]), row, rowNumber)
		if len(rowErrors) == 0 {
			if _, err := tx.ExecContext(c.Request.Context(), "SAVEPOINT import_unit_row"); err != nil {
				result.fatal = err
				return result
			}
			monto, _ := parseImportAmount(row[headers["monto_base"]])
			var dueDate any
			if index, exists := headers["dia_vencimiento"]; exists && index < len(row) && strings.TrimSpace(row[index]) != "" {
				day, _ := strconv.Atoi(strings.TrimSpace(row[index]))
				dueDate = day
			}
			_, err := tx.ExecContext(c.Request.Context(), `
				INSERT INTO unidades (nombre, codigo, tipo, monto_base, comunidad_id, dia_vencimiento, torre_bloque, estado)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
				strings.TrimSpace(row[headers["nombre"]]),
				strings.TrimSpace(row[headers["codigo"]]),
				strings.TrimSpace(row[headers["tipo"]]),
				monto,
				communityID,
				dueDate,
				strings.TrimSpace(row[headers["torre_bloque"]]),
				strings.TrimSpace(row[headers["estado"]]),
			)
			if err != nil {
				if _, rollbackErr := tx.ExecContext(c.Request.Context(), "ROLLBACK TO SAVEPOINT import_unit_row"); rollbackErr != nil {
					result.fatal = rollbackErr
					return result
				}
				rowErrors = append(rowErrors, importRowError{row: rowNumber, field: "fila", code: "registro_invalido", message: "row violates unit data constraints"})
			}
			if _, err := tx.ExecContext(c.Request.Context(), "RELEASE SAVEPOINT import_unit_row"); err != nil {
				result.fatal = err
				return result
			}
		}
		if len(rowErrors) > 0 {
			result.errorRows++
			for _, rowErr := range rowErrors {
				if err := insertImportError(c, tx, importID, rowErr.row, rowErr.field, rowErr.code, rowErr.message); err != nil {
					result.fatal = err
					return result
				}
			}
		} else {
			result.okRows++
		}
	}
	return result
}

func validateUnitRow(headers map[string]int, headerWidth int, row []string, rowNumber int) []importRowError {
	fields := []string{"nombre", "codigo", "tipo", "monto_base", "torre_bloque", "estado"}
	issues := make([]importRowError, 0)
	get := func(field string) string {
		index, exists := headers[field]
		if !exists || index >= len(row) {
			return ""
		}
		return strings.TrimSpace(row[index])
	}
	for _, field := range fields {
		if get(field) == "" {
			issues = append(issues, importRowError{row: rowNumber, field: field, code: "campo_requerido", message: "required value is empty: " + field})
		}
	}
	if raw := get("monto_base"); raw != "" {
		if value, err := parseImportAmount(raw); err != nil || value < 0 {
			issues = append(issues, importRowError{row: rowNumber, field: "monto_base", code: "numero_invalido", message: "monto_base must be a non-negative number"})
		}
	}
	if index, exists := headers["dia_vencimiento"]; exists && index < len(row) && strings.TrimSpace(row[index]) != "" {
		day, err := strconv.Atoi(strings.TrimSpace(row[index]))
		if err != nil || day < 1 || day > 31 {
			issues = append(issues, importRowError{row: rowNumber, field: "dia_vencimiento", code: "numero_invalido", message: "dia_vencimiento must be a day from 1 to 31"})
		}
	}
	if len(row) > headerWidth {
		issues = append(issues, importRowError{row: rowNumber, field: "fila", code: "columnas_extra", message: "row has more values than the header"})
	}
	return issues
}

func insertImportError(c *gin.Context, tx *sql.Tx, importID int64, row int, field, code, message string) error {
	_, err := tx.ExecContext(c.Request.Context(), `
		INSERT INTO importacion_errores (importacion_id, fila, campo, codigo, mensaje)
		VALUES ($1, $2, $3, $4, $5)`, importID, row, field, code, message)
	return err
}
