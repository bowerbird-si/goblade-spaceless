// Package spaceless applies the whitespace replacement from hedronium/spaceless-blade.
package spaceless

import "strings"

// The replacement follows hedronium/spaceless-blade v3.0.0 (MIT),
// src/SpacelessBladeProvider.php. See NOTICE for the upstream licence.

// Spaceless removes runs of ASCII whitespace between '>' and '<'. It implements
// the PHP @endspaceless replacement, preg_replace('/>\s+</', '><', $html).
// For example, Spaceless("<b>x</b> <i>y</i>") returns "<b>x</b><i>y</i>".
func Spaceless(html string) string {
	var out strings.Builder
	keptFrom := 0
	for i := 0; i < len(html); {
		if html[i] != '>' {
			i++
			continue
		}
		end := i + 1
		for end < len(html) && isSpace(html[end]) {
			end++
		}
		if end > i+1 && end < len(html) && html[end] == '<' {
			if keptFrom == 0 {
				out.Grow(len(html))
			}
			out.WriteString(html[keptFrom : i+1])
			keptFrom = end
		}
		i = end
	}
	if keptFrom == 0 {
		return html
	}
	out.WriteString(html[keptFrom:])
	return out.String()
}

func isSpace(b byte) bool {
	return b == ' ' || b >= '\t' && b <= '\r'
}
