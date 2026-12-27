export const languages = ['cURL', 'Python', 'JavaScript'] as const
// 界面上选择的请求路径与示例使用同一份定义。
export const modes = [
  { label: 'home.getModels', method: 'GET', path: '/models' },
  { label: 'home.send', method: 'POST', path: '/chat/completions' }
] as const

/** 生成可复制的请求。示例不持有或读取浏览器中的密钥，全部从调用方的环境变量取值。 */
export function requestExamples(base: string, mode: typeof modes[number]) {
  const endpoint = base + mode.path
  const chat = mode.method === 'POST'
  // 站点地址可能含特殊字符，分别使用 shell 和 JSON 的字面量转义。
  const shellUrl = endpoint.replace(/'/g, "'\\''")
  const url = JSON.stringify(endpoint)
  return [
    [
      `curl '${shellUrl}' \\`,
      '  -H "Authorization: Bearer $OPENAI_API_KEY"' + (chat ? ' \\' : ''),
      ...(chat ? [
        "  -H 'Content-Type: application/json' \\",
        "  -d '{",
        '    "model": "' + "'\"$MODEL_ID\"'" + '",',
        '    "messages": [{"role":"user","content":"Hello!"}]',
        "  }'"
      ] : [])
    ].join('\n'),
    [
      'import os, requests',
      '',
      `response = requests.${chat ? 'post' : 'get'}(`,
      `    ${url},`,
      '    headers={"Authorization": "Bearer " + os.environ["OPENAI_API_KEY"]},',
      ...(chat ? [
        '    json={',
        '        "model": os.environ["MODEL_ID"],',
        '        "messages": [{"role": "user", "content": "Hello!"}]',
        '    },'
      ] : []),
      '    timeout=60',
      ')',
      'response.raise_for_status()',
      'print(response.json())'
    ].join('\n'),
    [
      chat ? 'const { OPENAI_API_KEY, MODEL_ID } = process.env' : 'const { OPENAI_API_KEY } = process.env',
      'const response = await fetch(',
      `  ${url}, {`,
      ...(chat ? ["    method: 'POST',"] : []),
      '    headers: {',
      "      Authorization: 'Bearer ' + OPENAI_API_KEY,",
      ...(chat ? ["      'Content-Type': 'application/json'"] : []),
      '    },',
      ...(chat ? [
        '    body: JSON.stringify({',
        '      model: MODEL_ID,',
        "      messages: [{ role: 'user', content: 'Hello!' }]",
        '    })'
      ] : []),
      '  })',
      'console.log(await response.json())'
    ].join('\n')
  ]
}
