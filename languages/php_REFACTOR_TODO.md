# php 重构 TODO — 独立 emit/apply 函数转 Handler 方法

总目标：将所有操作 `*NodeEmitter` / `*ExtractionResult` / `*Edge` 的独立函数转为 `*PhpHandler` 方法。

## attributes.go（2 个）

- [ ] `emitPHPAttributeEdges` → `(h *PhpHandler) emitPHPAttributeEdges`
- [ ] `emitPHPAttributeSemanticEdges` → `(h *PhpHandler) emitPHPAttributeSemanticEdges`

## closures.go（1 个）

- [ ] `emitPhpClosureNodes` → `(h *PhpHandler) emitPhpClosureNodes`

## dataflow.go（2 个）

- [ ] `emitPhpDataflow` → `(h *PhpHandler) emitPhpDataflow`
- [ ] `phpCallerReceiverLookup` → `(h *PhpHandler) phpCallerReceiverLookup`

## extractor.go（1 个）

- [ ] `emitPhpCallEdges` → `(h *PhpHandler) emitPhpCallEdges`

## function_shape.go（2 个）

- [ ] `emitPHPFunctionShapeSubGraph` → `(h *PhpHandler) emitPHPFunctionShapeSubGraph`
- [ ] `emitPHPFunctionShape` → `(h *PhpHandler) emitPHPFunctionShape`

## phpdoc.go（2 个）

- [ ] `emitPHPDocCallableTypeEdges` → `(h *PhpHandler) emitPHPDocCallableTypeEdges`
- [ ] `emitPHPDocPropertyTypeEdge` → `(h *PhpHandler) emitPHPDocPropertyTypeEdge`

## reads.go（2 个）

- [ ] `phpEmitFieldReads` → `(h *PhpHandler) phpEmitFieldReads`
- [ ] `phpEmitFieldWrites` → `(h *PhpHandler) phpEmitFieldWrites`

## routes.go（3 个）

- [ ] `emitLaravelRoutes` → `(h *PhpHandler) emitLaravelRoutes`
- [ ] `phpEmitRouteEdges` → `(h *PhpHandler) phpEmitRouteEdges`

## symfony.go（2 个）

- [ ] `emitSymfonyRoutes` → `(h *PhpHandler) emitSymfonyRoutes`
- [ ] `emitSymfonyDoctrineEntities` → `(h *PhpHandler) emitSymfonyDoctrineEntities`

## thinkphp.go（2 个）

- [ ] `emitThinkPHPRoutes` → `(h *PhpHandler) emitThinkPHPRoutes`
- [ ] `thinkphpEmitRouteEdges` → `(h *PhpHandler) thinkphpEmitRouteEdges`

---

总计：~19 个函数
