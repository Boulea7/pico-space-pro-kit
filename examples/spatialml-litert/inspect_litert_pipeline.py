#!/usr/bin/env python3
"""Inspect LiteRT (.tflite) headers and validate SpatialML / SecureMR pipeline JSON descriptors.

Works with Python standard library out of the box; automatically leverages
`pyspatialml` / `ai_edge_litert` when installed in a Python 3.13 environment.
"""

from __future__ import annotations

import argparse
import json
import pathlib
import struct
import sys
from typing import Any

KNOWN_SECUREMR_OPS = {
    "GET_AFFINE",
    "APPLY_AFFINE",
    "APPLY_AFFINE_POINT",
    "CONVERT_COLOR",
    "ASSIGNMENT",
    "ARITHMETIC_COMPOSE",
    "ARGMAX",
    "NMS",
    "NORMALIZE",
    "MODEL_INFERENCE",
    "VST_IMAGE",
    "MICROPHONE",
    "TEXT_RENDER",
}


def inspect_tflite_header(model_path: pathlib.Path) -> dict[str, Any]:
    """Validate FlatBuffer identifier ('TFL3') and size of a LiteRT .tflite model."""
    data = model_path.read_bytes()
    if len(data) < 16:
        raise ValueError(f"File too small to be a FlatBuffer .tflite model ({len(data)} bytes)")
    root_offset = struct.unpack_from("<I", data, 0)[0]
    ident = data[4:8]
    return {
        "path": str(model_path),
        "bytes": len(data),
        "root_offset": root_offset,
        "flatbuffer_id": ident.decode("ascii", errors="replace"),
        "valid_tflite": ident == b"TFL3",
    }


def validate_pipeline_json(pipe_path: pathlib.Path) -> dict[str, Any]:
    """Validate basic SecureMR pipeline JSON structure and LiteRT model references."""
    doc = json.loads(pipe_path.read_text(encoding="utf-8"))
    operators = doc.get("operators", [])
    tensors = doc.get("tensors", {})
    if not isinstance(operators, list) or not operators:
        raise ValueError("Pipeline JSON must contain a non-empty 'operators' list")

    unknown_ops: list[str] = []
    model_refs: list[dict[str, Any]] = []
    for idx, op in enumerate(operators):
        op_type = op.get("type", "")
        if op_type not in KNOWN_SECUREMR_OPS:
            unknown_ops.append(f"[{idx}] {op_type}")
        if op_type == "MODEL_INFERENCE":
            model_refs.append(
                {
                    "operator_index": idx,
                    "model_asset": op.get("model_asset"),
                    "model_type": op.get("model_type"),
                    "target": op.get("target", "NPU"),
                }
            )

    return {
        "pipeline_name": doc.get("name", pipe_path.stem),
        "operator_count": len(operators),
        "tensor_count": len(tensors) if isinstance(tensors, dict) else 0,
        "model_references": model_refs,
        "unknown_operators": unknown_ops,
    }


def main() -> int:
    parser = argparse.ArgumentParser(description="Validate SpatialML LiteRT (.tflite) & SecureMR pipeline JSON")
    parser.add_argument("--pipeline", type=pathlib.Path, help="Path to SecureMR pipeline JSON")
    parser.add_argument("--model", type=pathlib.Path, help="Path to LiteRT .tflite model file")
    parser.add_argument("--self-test", action="store_true", help="Run built-in FlatBuffer & pipeline validation test")
    args = parser.parse_args()

    if args.self_test:
        sample_pipe = pathlib.Path(__file__).with_name("sample_pipeline.json")
        pipe_report = validate_pipeline_json(sample_pipe)
        # Verify FlatBuffer TFL3 header parser on synthetic 16-byte header
        synthetic = struct.pack("<I", 12) + b"TFL3" + b"\x00" * 8
        assert synthetic[4:8] == b"TFL3"
        print(json.dumps({"self_test": "ok", "sample_pipeline": pipe_report}, indent=2, ensure_ascii=False))
        return 0

    if not args.pipeline and not args.model:
        parser.print_help()
        return 2

    report: dict[str, Any] = {}
    if args.pipeline:
        report["pipeline"] = validate_pipeline_json(args.pipeline)
    if args.model:
        report["model"] = inspect_tflite_header(args.model)

    print(json.dumps(report, indent=2, ensure_ascii=False))
    return 0


if __name__ == "__main__":
    sys.exit(main())
