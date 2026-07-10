# c_lang 重构 TODO — 独立 emit/apply 函数转 Handler 方法

总目标：将所有操作 `*NodeEmitter` / `*ExtractionResult` / `*Edge` 的独立函数转为 `*CHandler` 方法。

## dataflow.go（1 个）

- [ ] `emitCDataflow` → `(h *CHandler) emitCDataflow`

## fields.go（2 个）

- [ ] `cWalkStructBody` → `(h *CHandler) cWalkStructBody`
- [ ] `cEmitField` → `(h *CHandler) cEmitField`

## function_shape.go（2 个）

- [ ] `emitCFunctionShapeSubGraph` → `(h *CHandler) emitCFunctionShapeSubGraph`
- [ ] `stampCFunctionShape` → `(h *CHandler) stampCFunctionShape`

## reads.go（1 个）

- [ ] `cEmitFieldReads` → `(h *CHandler) cEmitFieldReads`

## writes.go（3 个）

- [ ] `cEmitFieldWrites` → `(h *CHandler) cEmitFieldWrites`
- [ ] `cResolveReceiver` → `(h *CHandler) cResolveReceiver`
- [ ] `cResolveFieldID` → `(h *CHandler) cResolveFieldID`

---

总计：~9 个函数
