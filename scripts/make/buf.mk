# 编译protobuf代码
# 每添加新包需在此添加编译脚本
.PHONY: buf.gen
buf.gen:
	@$(MAKE) buf.lint
	@buf generate api/proto && cd api/gen/go && buf generate --template=../../../buf.gen.tag.yaml ../../proto && cd ../../../

# 检查protobuf代码
.PHONY: buf.lint
buf.lint:
	@buf lint
	@buf build -o - | buf breaking --against -
# 接口不兼容检测 buf breaking --against ../../.git#branch=main,subdir=start/petapis

# 生成单元测试代码
# 需要带有路径参数
# 使用形式 make gen-proto-test OUT=user/test/router
# sed -i 's!@PATH!$(OUT)!g' buf.gen.test.yaml
.PHONY: buf.gen-test
buf.gen-test:
	@cp buf.gentest.tpl && buf.gen.yaml && sed -i 's!@PATH!$(OUT)!g' buf.gen.yaml && buf generate && cp buf.gen.tpl buf.gen.yaml