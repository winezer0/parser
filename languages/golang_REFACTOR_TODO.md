# golang 重构 TODO — 独立 emit/apply 函数转 Handler 方法

总目标：将所有操作 `*NodeEmitter` / `*ExtractionResult` / `*Edge` 的独立函数转为 `*GoHandler` 方法。

## handler.go（6 个）

- [ ] `emitGoInstantiates` → `(h *GoHandler) emitGoInstantiates`
- [ ] `emitGoTypeRefs` → `(h *GoHandler) emitGoTypeRefs`
- [ ] `emitGoValueSels` → `(h *GoHandler) emitGoValueSels`
- [ ] `emitGoValueIdents` → `(h *GoHandler) emitGoValueIdents`
- [ ] `emitGoWrites` → `(h *GoHandler) emitGoWrites`
- [ ] `emitGoFuncDataflows` → `(h *GoHandler) emitGoFuncDataflows`

## edges.go（3 个）

- [ ] `emitGoThrowsEdges` → `(h *GoHandler) emitGoThrowsEdges`
- [ ] `scanGoPragmas` → `(h *GoHandler) scanGoPragmas`
- [ ] `resolveConstAliasChain` → `(h *GoHandler) resolveConstAliasChain`
- [ ] `recordGoGRPCStubVar` → `(h *GoHandler) recordGoGRPCStubVar`

## type_edges.go（4 个）

- [ ] `emitTypeRefEdge` → `(h *GoHandler) emitTypeRefEdge`
- [ ] `emitInstantiatesEdge` → `(h *GoHandler) emitInstantiatesEdge`
- [ ] `emitValueRefEdge` → `(h *GoHandler) emitValueRefEdge`
- [ ] `resolveTypeToNode` → `(h *GoHandler) resolveTypeToNode`

## call_edges.go（5 个）

- [ ] `emitGoCallEdge` → `(h *GoHandler) emitGoCallEdge`
- [ ] `emitGoCallEdgeWithTempAdvanced` → `(h *GoHandler) emitGoCallEdgeWithTempAdvanced`
- [ ] `emitGoCallEdgeWithTemp` → `(h *GoHandler) emitGoCallEdgeWithTemp`
- [ ] `stampGoReturnUsage` → `(h *GoHandler) stampGoReturnUsage`
- [ ] `resolveSpawnTarget` → `(h *GoHandler) resolveSpawnTarget`

## channels.go（3 个）

- [ ] `emitGoChannelEdges` → `(h *GoHandler) emitGoChannelEdges`
- [ ] `emitGoChannelSend` → `(h *GoHandler) emitGoChannelSend`
- [ ] `emitGoChannelRecv` → `(h *GoHandler) emitGoChannelRecv`

## dataflow.go（1 个）

- [ ] `emitGoDataflow` → `(h *GoHandler) emitGoDataflow`

## closures.go（2 个）

- [ ] `emitGoClosureNodes` → `(h *GoHandler) emitGoClosureNodes`
- [ ] `emitGoClosureCaptures` → `(h *GoHandler) emitGoClosureCaptures`

## function_shape.go（10 个）

- [ ] `emitGoFunctionShape` → `(h *GoHandler) emitGoFunctionShape`
- [ ] `emitGoParamNodes` → `(h *GoHandler) emitGoParamNodes`
- [ ] `emitSingleParam` → `(h *GoHandler) emitSingleParam`
- [ ] `emitParamTypeEdge` → `(h *GoHandler) emitParamTypeEdge`
- [ ] `emitParamSimpleType` → `(h *GoHandler) emitParamSimpleType`
- [ ] `emitTypedAsConcept` → `(h *GoHandler) emitTypedAsConcept`
- [ ] `emitTypedAsConceptPtr` → `(h *GoHandler) emitTypedAsConceptPtr`
- [ ] `emitTypedAsConceptMulti` → `(h *GoHandler) emitTypedAsConceptMulti`
- [ ] `emitGoCompositeType` → `(h *GoHandler) emitGoCompositeType`
- [ ] `emitGoReturnEdges` → `(h *GoHandler) emitGoReturnEdges`

## generic_params.go（1 个）

- [ ] `emitGoGenericParamNodes` → `(h *GoHandler) emitGoGenericParamNodes`

## struct_fields.go（2 个）

- [ ] `emitGoStructFields` → `(h *GoHandler) emitGoStructFields`
- [ ] `emitGoFieldNode` → `(h *GoHandler) emitGoFieldNode`

## gin.go（2 个）

- [ ] `emitGoGinRoutes` → `(h *GoHandler) emitGoGinRoutes`
- [ ] `mineGinMiddleware` → `(h *GoHandler) mineGinMiddleware`

## sql.go（2 个）

- [ ] `emitGoSQLEvents` → `(h *GoHandler) emitGoSQLEvents`
- [ ] `emitGoSQLCallsiteEdges` → `(h *GoHandler) emitGoSQLCallsiteEdges`

## strings.go（1 个）

- [ ] `emitGoStringEvents` → `(h *GoHandler) emitGoStringEvents`

## flags.go（1 个）

- [ ] `emitGoFlagChecks` → `(h *GoHandler) emitGoFlagChecks`

## configs.go（1 个）

- [ ] `emitGoConfigKeys` → `(h *GoHandler) emitGoConfigKeys`

## pubsub.go（1 个）

- [ ] `emitGoPubsubEvents` → `(h *GoHandler) emitGoPubsubEvents`

## observability.go（1 个）

- [ ] `emitGoObservabilityEvents` → `(h *GoHandler) emitGoObservabilityEvents`

## websocket.go（2 个）

- [ ] `emitGoWebSocketEvents` → `(h *GoHandler) emitGoWebSocketEvents`
- [ ] `emitGoWebSocketEdges` → `(h *GoHandler) emitGoWebSocketEdges`

## orm.go / orm_helpers.go（2 个）

- [ ] `detectGoORMModel` → `(h *GoHandler) detectGoORMModel`
- [ ] `rewireORMTableNameOverrides` → `(h *GoHandler) rewireORMTableNameOverrides`

## temporal*.go（6 个）

- [ ] `markGoTemporalWrapper` → `(h *GoHandler) markGoTemporalWrapper`
- [ ] `applyGoTemporalRegisterMeta` → `(h *GoHandler) applyGoTemporalRegisterMeta`
- [ ] `applyGoTemporalDispatchMeta` → `(h *GoHandler) applyGoTemporalDispatchMeta`
- [ ] `applyGoTemporalHandlerMeta` → `(h *GoHandler) applyGoTemporalHandlerMeta`
- [ ] `applyGoTemporalSignalQueryMeta` → `(h *GoHandler) applyGoTemporalSignalQueryMeta`
- [ ] `applyGoTemporalStartMeta` → `(h *GoHandler) applyGoTemporalStartMeta`

## grpc.go（1 个）

- [ ] `applyGoGRPCRegisterMeta` → `(h *GoHandler) applyGoGRPCRegisterMeta`

---

总计：~55 个函数
