SHADER_SRC := $(wildcard layout/shaders/source/*.hlsl)
SHADER_SPV := $(patsubst layout/shaders/source/%.hlsl,layout/shaders/compiled/spirv/%.spv,$(SHADER_SRC))

.PHONY: shaders
shaders: $(SHADER_SPV)

# shadercross/DXC unconditionally emit the QuadControlKHR capability on every
# shader regardless of whether it's used (a known DXC->SPIR-V quirk - it's not
# content-driven, every shader gets it). Most drivers tolerate the unmet
# requirement, but it's a spec violation the Vulkan validation layer correctly
# flags, and a real portability risk on a stricter driver/backend. spirv-opt's
# --trim-capabilities pass strips capabilities the shader doesn't actually use.
layout/shaders/compiled/spirv/%.vert.spv: layout/shaders/source/%.vert.hlsl
	shadercross $< -s HLSL -d SPIRV -t vertex -e main -o $@
	spirv-opt --trim-capabilities $@ -o $@

layout/shaders/compiled/spirv/%.frag.spv: layout/shaders/source/%.frag.hlsl
	shadercross $< -s HLSL -d SPIRV -t fragment -e main -o $@
	spirv-opt --trim-capabilities $@ -o $@
