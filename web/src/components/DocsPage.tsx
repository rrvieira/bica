import { Download, FileJson } from 'lucide-react'
import { Fragment, useEffect, useState, type ReactNode } from 'react'
import { Markdown } from '../text'
import { State } from './State'

// The parts of an OpenAPI 3.1 document the page shows.

interface Schema {
  $ref?: string
  type?: string | string[]
  format?: string
  description?: string
  enum?: unknown[]
  const?: unknown
  default?: unknown
  examples?: unknown[]
  pattern?: string
  minimum?: number
  maximum?: number
  minLength?: number
  maxLength?: number
  minItems?: number
  maxItems?: number
  items?: Schema
  properties?: Record<string, Schema>
  required?: string[]
  additionalProperties?: boolean | Schema
  oneOf?: Schema[]
}

interface Parameter {
  $ref?: string
  name: string
  in: string
  required?: boolean
  description?: string
  schema?: Schema
}

interface MediaType {
  schema?: Schema
  examples?: Record<string, { summary?: string; value: unknown }>
}

interface Response {
  $ref?: string
  description: string
  content?: Record<string, MediaType>
}

interface Operation {
  operationId: string
  tags?: string[]
  summary?: string
  description?: string
  parameters?: Parameter[]
  requestBody?: { required?: boolean; content: Record<string, MediaType> }
  responses: Record<string, Response>
}

type PathItem = { parameters?: Parameter[] } & Partial<Record<Method, Operation>>

const METHODS = ['get', 'put', 'post', 'delete'] as const
type Method = (typeof METHODS)[number]

interface Spec {
  info: { title: string; version: string; summary?: string; description?: string }
  tags?: { name: string; description?: string }[]
  paths: Record<string, PathItem>
  components: {
    schemas: Record<string, Schema>
    parameters?: Record<string, Parameter>
    responses?: Record<string, Response>
  }
}

const SPEC_URL = '/api/openapi.json'

/** The name of the component a $ref points to. */
const refName = (ref: string) => ref.slice(ref.lastIndexOf('/') + 1)

/** The API's reference, read from its OpenAPI document: what populators are
 *  written from. */
export function DocsPage() {
  const [spec, setSpec] = useState<Spec | null>(null)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    const ctrl = new AbortController()
    fetch(SPEC_URL, { signal: ctrl.signal })
      .then((res) => {
        if (!res.ok) throw new Error(`${res.status} ${res.statusText}`)
        return res.json() as Promise<Spec>
      })
      .then(setSpec)
      .catch((err: Error) => {
        if (!ctrl.signal.aborted) setError(err.message)
      })
    return () => ctrl.abort()
  }, [])

  // Scrolls to the anchor in the address once there is something to scroll to.
  useEffect(() => {
    if (spec && window.location.hash) document.getElementById(window.location.hash.slice(1))?.scrollIntoView()
  }, [spec])

  if (!spec) return error ? <State icon={<FileJson size={40} />} title="Couldn’t load the API’s description">{error}</State> : null

  const resolveParam = (p: Parameter) => (p.$ref ? spec.components.parameters![refName(p.$ref)] : p)
  const resolveResponse = (r: Response) => (r.$ref ? spec.components.responses![refName(r.$ref)] : r)

  const operations: { path: string; method: Method; op: Operation; params: Parameter[] }[] = []
  // In the document's order, which puts what matters first: sending a
  // section before getting one.
  for (const [path, item] of Object.entries(spec.paths)) {
    for (const key of Object.keys(item)) {
      const method = METHODS.find((m) => m === key)
      const op = method && item[method]
      if (op) operations.push({ path, method, op, params: [...(item.parameters ?? []), ...(op.parameters ?? [])].map(resolveParam) })
    }
  }

  return (
    <div className="docs">
      <header className="docs-head">
        <h1>
          {spec.info.title} API <span className="docs-version">{spec.info.version}</span>
        </h1>
        {spec.info.summary && <p className="docs-summary">{spec.info.summary}</p>}
        <p className="docs-links">
          <a className="btn" href={SPEC_URL} target="_blank" rel="noreferrer">
            <Download size={15} aria-hidden /> openapi.json
          </a>
          <span>
            Base URL <code>{window.location.origin}</code>
          </span>
        </p>
        {spec.info.description && <Markdown className="docs-text" text={spec.info.description} />}
      </header>

      <nav className="docs-toc" aria-label="Contents">
        {(spec.tags ?? []).map((tag) => (
          <div key={tag.name}>
            <h2>{tag.name}</h2>
            <ul>
              {operations
                .filter((o) => o.op.tags?.includes(tag.name))
                .map((o) => (
                  <li key={o.op.operationId}>
                    <a href={`#${o.op.operationId}`}>
                      <span className={`method ${o.method}`}>{o.method.toUpperCase()}</span> {o.path}
                    </a>
                  </li>
                ))}
            </ul>
          </div>
        ))}
        <div>
          <h2>Schemas</h2>
          <ul className="docs-toc-schemas">
            {Object.keys(spec.components.schemas).map((name) => (
              <li key={name}>
                <a href={`#schema-${name}`}>{name}</a>
              </li>
            ))}
          </ul>
        </div>
      </nav>

      {(spec.tags ?? []).map((tag) => (
        <section key={tag.name} className="docs-tag">
          <h2>{tag.name}</h2>
          {tag.description && <p className="docs-muted">{tag.description}</p>}
          {operations
            .filter((o) => o.op.tags?.includes(tag.name))
            .map((o) => (
              <OperationView key={o.op.operationId} {...o} resolveResponse={resolveResponse} />
            ))}
        </section>
      ))}

      <section className="docs-tag">
        <h2>Schemas</h2>
        {Object.entries(spec.components.schemas).map(([name, schema]) => (
          <SchemaView key={name} name={name} schema={schema} />
        ))}
      </section>
    </div>
  )
}

interface OperationProps {
  path: string
  method: Method
  op: Operation
  params: Parameter[]
  resolveResponse: (r: Response) => Response
}

function OperationView({ path, method, op, params, resolveResponse }: OperationProps) {
  const body = op.requestBody
  return (
    <article className="docs-op" id={op.operationId}>
      <h3>
        <span className={`method ${method}`}>{method.toUpperCase()}</span>
        <code className="docs-path">{path}</code>
      </h3>
      {op.summary && <p className="docs-op-summary">{op.summary}</p>}
      {op.description && <Markdown className="docs-text" text={op.description} />}

      {params.length > 0 && (
        <>
          <h4>Parameters</h4>
          <dl className="docs-fields">
            {params.map((p) => (
              <Fragment key={p.name}>
                <dt>
                  <code>{p.name}</code> <span className="docs-muted">{p.in}</span>
                </dt>
                <dd>
                  {p.description && <Markdown text={p.description} />}
                  {p.schema && <Constraints schema={p.schema} />}
                </dd>
              </Fragment>
            ))}
          </dl>
        </>
      )}

      {body && (
        <>
          <h4>Body</h4>
          {Object.entries(body.content).map(([type, media]) => (
            <div key={type} className="docs-body">
              <p>
                <code>{type}</code>
                {media.schema && (
                  <>
                    {' '}
                    · <TypeName schema={media.schema} />
                  </>
                )}
              </p>
              {Object.entries(media.examples ?? {}).map(([name, ex]) => (
                <details key={name} className="docs-example">
                  <summary>Example: {ex.summary ?? name}</summary>
                  <pre>{JSON.stringify(ex.value, null, 2)}</pre>
                </details>
              ))}
            </div>
          ))}
        </>
      )}

      <h4>Responses</h4>
      <dl className="docs-fields">
        {Object.entries(op.responses).map(([status, r]) => {
          const res = resolveResponse(r)
          return (
            <Fragment key={status}>
              <dt>
                <span className={`status s${status[0]}`}>{status}</span>
              </dt>
              <dd>
                <Markdown text={res.description} />
                {Object.entries(res.content ?? {}).map(([type, media]) => (
                  <p key={type} className="docs-muted">
                    <code>{type}</code>
                    {media.schema && (
                      <>
                        {' '}
                        · <TypeName schema={media.schema} />
                      </>
                    )}
                  </p>
                ))}
              </dd>
            </Fragment>
          )
        })}
      </dl>

      <pre className="docs-curl">{curlOf(method, path, params, body ? Object.keys(body.content)[0] : undefined)}</pre>
    </article>
  )
}

/** A curl command that sends the request, with example parameters. */
function curlOf(method: Method, path: string, params: Parameter[], contentType?: string): string {
  let url = path
  for (const p of params) {
    if (p.in !== 'path') continue
    const example = p.schema?.examples?.[0]
    url = url.replace(`{${p.name}}`, typeof example === 'string' ? example : `<${p.name}>`)
  }
  const lines = [`curl${method === 'get' ? '' : ` -X ${method.toUpperCase()}`} '${window.location.origin}${url}'`]
  if (contentType === 'application/json') lines.push(`-H 'Content-Type: application/json' -d @body.json`)
  else if (contentType) lines.push(`-H 'Content-Type: image/jpeg' --data-binary @photo.jpg`)
  return lines.join(' \\\n  ')
}

function SchemaView({ name, schema }: { name: string; schema: Schema }) {
  const props = Object.entries(schema.properties ?? {})
  return (
    <article className="docs-schema" id={`schema-${name}`}>
      <h3>{name}</h3>
      {schema.description && <Markdown className="docs-text" text={schema.description} />}
      {props.length === 0 && !schema.oneOf && (
        <p className="docs-muted">
          <TypeName schema={schema} />
          <Constraints schema={schema} />
        </p>
      )}
      {schema.oneOf && (
        <p className="docs-muted">
          One of{' '}
          {schema.oneOf.map((s, i) => (
            <Fragment key={i}>
              {i > 0 && ', '}
              <TypeName schema={s} />
            </Fragment>
          ))}
          , by its <code>type</code>.
        </p>
      )}
      {props.length > 0 && (
        <dl className="docs-fields">
          {props.map(([prop, s]) => (
            <Fragment key={prop}>
              <dt>
                <code>{prop}</code>
                {schema.required?.includes(prop) && <span className="docs-required">required</span>}
              </dt>
              <dd>
                <span className="docs-type">
                  <TypeName schema={s} />
                </span>
                {s.description && <Markdown text={s.description} />}
                <Constraints schema={s} />
              </dd>
            </Fragment>
          ))}
        </dl>
      )}
    </article>
  )
}

/** The type of a schema, its components linked. */
function TypeName({ schema: s }: { schema: Schema }): ReactNode {
  if (s.$ref) {
    const name = refName(s.$ref)
    return <a href={`#schema-${name}`}>{name}</a>
  }
  if (s.oneOf) {
    return s.oneOf.map((o, i) => (
      <Fragment key={i}>
        {i > 0 && ' | '}
        <TypeName schema={o} />
      </Fragment>
    ))
  }
  if (s.enum) return s.enum.map((v) => JSON.stringify(v)).join(' | ')
  if (s.const !== undefined) return JSON.stringify(s.const)
  if (s.type === 'array' && s.items) {
    return (
      <>
        <TypeName schema={s.items} />
        []
      </>
    )
  }
  if (s.type === 'object' && s.additionalProperties && typeof s.additionalProperties === 'object') {
    return (
      <>
        map of <TypeName schema={s.additionalProperties} />
      </>
    )
  }
  const type = Array.isArray(s.type) ? s.type.join(' | ') : (s.type ?? 'any')
  return s.format ? `${type} (${s.format})` : type
}

/** Limits and defaults of a schema. */
function Constraints({ schema: s }: { schema: Schema }) {
  const parts: ReactNode[] = []
  if (s.maxLength !== undefined) parts.push(`at most ${s.maxLength} characters`)
  if (s.minItems !== undefined) parts.push(`at least ${s.minItems}`)
  if (s.maxItems !== undefined) parts.push(`at most ${s.maxItems}`)
  if (s.minimum !== undefined) parts.push(`from ${s.minimum}`)
  if (s.maximum !== undefined) parts.push(`to ${s.maximum}`)
  if (s.default !== undefined) parts.push(`default ${JSON.stringify(s.default)}`)
  if (s.pattern) parts.push(<code key="pattern">{s.pattern}</code>)
  if (parts.length === 0) return null
  return (
    <span className="docs-constraints">
      {parts.map((p, i) => (
        <Fragment key={i}>
          {i > 0 && ' · '}
          {p}
        </Fragment>
      ))}
    </span>
  )
}
