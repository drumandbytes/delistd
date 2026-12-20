"""Convert `delistd mcp` tools for the Google GenAI Python SDK.

google-genai 3.12.0 crashes in mcp_to_gemini_tool on any schema that has
`additionalProperties: false` (AttributeError: 'bool' object has no attribute
'items'). Delistd keeps that keyword on purpose, so strip it from the
client-side copy before converting. The server is unchanged.

    pip install google-genai mcp
    python examples/gemini_mcp_tools.py /path/to/delistd

The demo starts `delistd mcp --demo` (fake data) and makes no network calls.
"""
import asyncio
import sys

from google.genai import _mcp_utils
from mcp import ClientSession, StdioServerParameters
from mcp.client.stdio import stdio_client


def strip_additional_properties(node):
    if isinstance(node, dict):
        return {k: strip_additional_properties(v) for k, v in node.items() if k != "additionalProperties"}
    if isinstance(node, list):
        return [strip_additional_properties(v) for v in node]
    return node


def to_gemini_tool(mcp_tool):
    field = "input_schema" if hasattr(mcp_tool, "input_schema") else "inputSchema"  # mcp 2.x / 1.x
    fixed = mcp_tool.model_copy(update={field: strip_additional_properties(getattr(mcp_tool, field))})
    return _mcp_utils.mcp_to_gemini_tool(fixed)


async def main(binary):
    params = StdioServerParameters(command=binary, args=["mcp", "--demo"])
    async with stdio_client(params) as (read, write):
        async with ClientSession(read, write) as session:
            await session.initialize()
            tools = (await session.list_tools()).tools
            declared = [to_gemini_tool(t) for t in tools]
            print(f"converted {len(declared)} of {len(tools)} tools")


if __name__ == "__main__":
    asyncio.run(main(sys.argv[1] if len(sys.argv) > 1 else "delistd"))
