# cpp 重构 TODO — 独立 emit/apply 函数转 Handler 方法

总目标：将所有操作 `*NodeEmitter` / `*ExtractionResult` / `*Edge` 的独立函数转为 `*CppHandler` 方法。

## calls.go（4 个）

- [ ] `emitCppDeferredCalls` → `(h *CppHandler) emitCppDeferredCalls`
- [ ] `emitCppNewCallEdge` → `(h *CppHandler) emitCppNewCallEdge`
- [ ] `buildCppMethodIndex` → `(h *CppHandler) buildCppMethodIndex`
- [ ] `findCppMethodInfo` → `(h *CppHandler) findCppMethodInfo`

## closures.go（1 个）

- [ ] `emitCppClosureNodes` → `(h *CppHandler) emitCppClosureNodes`

## dataflow.go（3 个）

- [ ] `emitCppDataflow` → `(h *CppHandler) emitCppDataflow`
- [ ] `findCppOwnerReceiver` → `(h *CppHandler) findCppOwnerReceiver`

## framework.go（3 个）

- [ ] `emitCppFrameworkEdges` → `(h *CppHandler) emitCppFrameworkEdges`
- [ ] `markQtObjectClasses` → `(h *CppHandler) markQtObjectClasses`
- [ ] `emitQtSignalCalls` → `(h *CppHandler) emitQtSignalCalls`

## function_shape.go（2 个）

- [ ] `emitCppFunctionShapeSubGraph` → `(h *CppHandler) emitCppFunctionShapeSubGraph`
- [ ] `stampCppFunctionShape` → `(h *CppHandler) stampCppFunctionShape`

## generic_params.go（1 个）

- [ ] `emitCppTemplateParams` → `(h *CppHandler) emitCppTemplateParams`

## reads.go（1 个）

- [ ] `emitCppReads` → `(h *CppHandler) emitCppReads`

## writes.go（2 个）

- [ ] `emitCppWrites` → `(h *CppHandler) emitCppWrites`
- [ ] `buildCppFieldIndex` → `(h *CppHandler) buildCppFieldIndex`

---

总计：~18 个函数
