# java 重构 TODO — 独立 emit/apply 函数转 Handler 方法

总目标：将所有操作 `*NodeEmitter` / `*ExtractionResult` / `*Edge` 的独立函数转为 `*JavaHandler` 方法。

## dataflow.go（5 个）

- [ ] `emitJavaDataflow` → `(h *JavaHandler) emitJavaDataflow`
- [ ] `buildJavaFieldInfoIndex` → `(h *JavaHandler) buildJavaFieldInfoIndex`
- [ ] `resolveJavaOwnerReceiver` → `(h *JavaHandler) resolveJavaOwnerReceiver`

## closures.go（1 个）

- [ ] `emitJavaClosureNodes` → `(h *JavaHandler) emitJavaClosureNodes`

## edges.go（2 个）

- [ ] `emitJavaAnnotationEdges` → `(h *JavaHandler) emitJavaAnnotationEdges`
- [ ] `emitJavaThrowsEdges` → `(h *JavaHandler) emitJavaThrowsEdges`

## fields.go（3 个）

- [ ] `buildJavaFieldIndex` → `(h *JavaHandler) buildJavaFieldIndex`
- [ ] `resolveJavaFieldReceiver` → `(h *JavaHandler) resolveJavaFieldReceiver`
- [ ] `emitJavaFieldEdges` → `(h *JavaHandler) emitJavaFieldEdges`

## function_shape.go（4 个）

- [ ] `emitJavaFunctionShape` → `(h *JavaHandler) emitJavaFunctionShape`
- [ ] `emitJavaParamNodes` → `(h *JavaHandler) emitJavaParamNodes`
- [ ] `emitJavaReturnEdges` → `(h *JavaHandler) emitJavaReturnEdges`
- [ ] `emitJavaGenericParamNodes` → `(h *JavaHandler) emitJavaGenericParamNodes`

## reads.go（4 个）

- [ ] `emitJavaReads` → `(h *JavaHandler) emitJavaReads`
- [ ] `emitJavaWrites` → `(h *JavaHandler) emitJavaWrites`
- [ ] `emitJavaReadWriteEdge` → `(h *JavaHandler) emitJavaReadWriteEdge`
- [ ] `resolveJavaFieldAccessReceiver` → `(h *JavaHandler) resolveJavaFieldAccessReceiver`

## orm.go（1 个）

- [ ] `emitJavaORMEdges` → `(h *JavaHandler) emitJavaORMEdges`

## spring_config.go（1 个）

- [ ] `mineSpringConfigReads` → `(h *JavaHandler) mineSpringConfigReads`

---

总计：~19 个函数
