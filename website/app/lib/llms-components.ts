import {
  CHAPTERS,
  STORIES,
  buildFullExample,
  getStoriesByChapter,
  getStory,
  type ComponentStory,
} from '~/data/components';
import { localePath, type Locale } from '~/lib/i18n';

export function renderComponentMarkdown(story: ComponentStory, locale: Locale): string {
  const url = localePath(locale, `/components/${story.chapterId}/${story.slug}`);
  const pkgUrl = `https://pkg.go.dev/github.com/ScaredCube/Yurui/${story.pkg}#${story.pkgSymbol}`;
  const sourceUrl = `https://github.com/ScaredCube/Yurui/blob/main/${story.sourceFile}`;

  const lines: string[] = [
    `# ${story.title[locale]} (${url})`,
    '',
    story.summary[locale],
    '',
    `- Package: \`github.com/ScaredCube/Yurui/${story.pkg}\``,
    `- Source: [${story.sourceFile}](${sourceUrl})`,
    `- GoDoc: [pkg.go.dev](${pkgUrl})`,
    '',
    '## Snippet',
    '',
    '```go',
    story.snippet,
    '```',
    '',
    '## Full Example',
    '',
    '```go',
    buildFullExample(story),
    '```',
    '',
    '## API Reference',
  ];

  if (story.constructors.length > 0) {
    lines.push('', '### Constructors', '');
    for (const sig of story.constructors) {
      lines.push(`- \`${sig}\``);
    }
  }

  if (story.methods.length > 0) {
    lines.push('', '### Methods', '');
    for (const m of story.methods) {
      lines.push(`- \`${m}\``);
    }
  }

  return lines.join('\n');
}

export function renderComponentsLlmsIndex(): string {
  const sections: string[] = [];

  for (const locale of ['en', 'zh'] as const) {
    const heading = locale === 'zh' ? '# Yurui 组件库' : '# Yurui Components';
    const lines: string[] = [heading];

    for (const ch of CHAPTERS) {
      lines.push('', `- **${ch.title[locale]}**`);
      for (const st of getStoriesByChapter(ch.id)) {
        const mdUrl = localePath(locale, `/components/${st.chapterId}/${st.slug}.md`);
        lines.push(`  - [${st.title[locale]}](${mdUrl}): ${st.summary[locale]}`);
      }
    }

    sections.push(lines.join('\n'));
  }

  return sections.join('\n\n');
}

export function renderComponentsLlmsFull(): string {
  const blocks: string[] = [];
  for (const locale of ['en', 'zh'] as const) {
    for (const st of STORIES) {
      blocks.push(renderComponentMarkdown(st, locale));
    }
  }
  return blocks.join('\n\n');
}

export function serveComponentMarkdown(pathname: string): Response | undefined {
  const match = pathname.match(/^(?:\/(zh))?\/components\/([^/]+)\/([^/]+)\.md$/);
  if (!match) return undefined;

  const locale: Locale = match[1] === 'zh' ? 'zh' : 'en';
  const story = getStory(match[2], match[3]);
  if (!story) return undefined;

  return new Response(renderComponentMarkdown(story, locale), {
    headers: { 'Content-Type': 'text/markdown; charset=utf-8' },
  });
}
