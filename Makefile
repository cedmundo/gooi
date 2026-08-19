SHADER_SRC := $(wildcard shaders/source/*.hlsl)
SHADER_SPV := $(patsubst shaders/source/%.hlsl,shaders/compiled/spirv/%.spv,$(SHADER_SRC))

.PHONY: shaders
shaders: $(SHADER_SPV)

# shadercross/DXC unconditionally emit the QuadControlKHR capability on every
# shader regardless of whether it's used (a known DXC->SPIR-V quirk - it's not
# content-driven, every shader gets it). Most drivers tolerate the unmet
# requirement, but it's a spec violation the Vulkan validation layer correctly
# flags, and a real portability risk on a stricter driver/backend. spirv-opt's
# --trim-capabilities pass strips capabilities the shader doesn't actually use.
shaders/compiled/spirv/%.vert.spv: shaders/source/%.vert.hlsl
	shadercross $< -s HLSL -d SPIRV -t vertex -e main -o $@
	spirv-opt --trim-capabilities $@ -o $@

shaders/compiled/spirv/%.frag.spv: shaders/source/%.frag.hlsl
	shadercross $< -s HLSL -d SPIRV -t fragment -e main -o $@
	spirv-opt --trim-capabilities $@ -o $@
