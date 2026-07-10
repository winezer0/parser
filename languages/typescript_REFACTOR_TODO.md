# typescript 重构 TODO — 独立 emit/apply 函数转 Handler 方法

总目标：将所有操作 `*NodeEmitter` / `*ExtractionResult` / `*Edge` 的独立函数转为 `*TSHandler` 方法。

## edges.go（8 个）

- [ ] `emitTSClassHeritage` → `(h *TSHandler) emitTSClassHeritage`
- [ ] `emitTSInterfaceHeritage` → `(h *TSHandler) emitTSInterfaceHeritage`
- [ ] `emitTSHeritageClause` → `(h *TSHandler) emitTSHeritageClause`
- [ ] `emitTSClauseTargets` → `(h *TSHandler) emitTSClauseTargets`
- [ ] `emitTSMethodAnnotationEdges` → `(h *TSHandler) emitTSMethodAnnotationEdges`
- [ ] `emitTSAnnotationEdges` → `(h *TSHandler) emitTSAnnotationEdges`

## function_shape.go（5 个）

- [ ] `emitTSFunctionShapeSubGraph` → `(h *TSHandler) emitTSFunctionShapeSubGraph`
- [ ] `emitTSFunctionShape` → `(h *TSHandler) emitTSFunctionShape`
- [ ] `emitTSParamNodes` → `(h *TSHandler) emitTSParamNodes`
- [ ] `emitTSReturnEdges` → `(h *TSHandler) emitTSReturnEdges`
- [ ] `emitTSGenericParamNodes` → `(h *TSHandler) emitTSGenericParamNodes`

## dataflow.go（1 个）

- [ ] `emitTSDataflow` → `(h *TSHandler) emitTSDataflow`

## closures.go（2 个）

- [ ] `emitTSClosureNodes` → `(h *TSHandler) emitTSClosureNodes`
- [ ] `emitTSClosureCaptures` → `(h *TSHandler) emitTSClosureCaptures`

## jsx.go（1 个）

- [ ] `emitJSXRenderEdges` → `(h *TSHandler) emitJSXRenderEdges`

## nestjs.go（5 个）

- [ ] `walkClassMembers` → `(h *TSHandler) walkClassMembers`
- [ ] `dispatchConstructorMembers` → `(h *TSHandler) dispatchConstructorMembers`
- [ ] `dispatchClassField` → `(h *TSHandler) dispatchClassField`
- [ ] `emitInjectFromDecorator` → `(h *TSHandler) emitInjectFromDecorator`
- [ ] `emitProvidersFromObject` → `(h *TSHandler) emitProvidersFromObject`
- [ ] `emitDispatchFromDecorator` → `(h *TSHandler) emitDispatchFromDecorator`

## orm.go（1 个）

- [ ] `detectTypeScriptORMModel` → `(h *TSHandler) detectTypeScriptORMModel`

---

总计：~29 个函数
