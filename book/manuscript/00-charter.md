---
title: "The HADES Charter"
---

# The HADES Charter

HADES is an acronym, and in this book it is used as a specification. Each letter
names a property that the system either has or does not have, and each one can be
tested. The five properties are not marketing; they are the acceptance criteria
that the implementation in Part IV is measured against.

| Letter | Property | What the property commits to | How it is tested |
|---|---|---|---|
| **H** | Hybrid | Classical and post-quantum components run together, so the connection survives the failure of either assumption | A handshake is only counted as protected if the negotiated group contains a post-quantum component, and a classical client can still connect when fallback is permitted |
| **A** | Agile | The algorithm lives in policy, not in compiled code, and a second mathematical family is available behind the same interface | The group registry is the only place that names an algorithm; adding a standard is a registry entry, not a release |
| **D** | Drop-in | Protection arrives without modifying the application, its build or its dependencies | The sidecar terminates TLS in front of unmodified software; the upstream process is unaware of the migration |
| **E** | Ephemeral | Every connection uses fresh key material, so traffic captured today is not decryptable later by an adversary who later breaks the classical key exchange | Key agreement is ephemeral by construction; no session key is ever reused |
| **S** | Sovereign | Keys and trust remain with the operator, with no custodial middleman and no dependency on a third party adding a root to a list | Identity is an ML-DSA-65 key pair held by the operator, published and pinned out of band |

## Why these five

The choice of properties is driven by the three deployment facts that Part I
establishes, and each letter answers one of them.

The edge has already been solved by content delivery networks and browsers, so the
remaining work is on servers and in the gap between the edge and the application.
That is the **Drop-in** property: the systems that need to be upgraded are exactly
the ones that cannot be rebuilt, and a transition that requires a rebuild will not
happen on the long tail.

The identity layer is blocked by the certificate ecosystem, and a system that waits
for the ecosystem solves nothing for the next five years. That is the **Sovereign**
property: identity is issued by the operator and pinned by the peer, which is
exactly the trust model that transparency-log-based software signing already uses
for key rotation.

And the finding of 30 November 2026 demonstrated that the mathematics underneath
the current standards may be replaced inside the planning horizon of any long-lived
system. That is the **Agile** property, and it is why the HQC group appears in the
registry before its standard exists.

**Hybrid** and **Ephemeral** complete the set because they are the two properties
that protect the data rather than the process. Hybrid means a break of one family
does not reveal the traffic. Ephemeral means a break of the classical family in
twenty years does not reveal traffic captured today, which is the harvest-now,
decrypt-later problem that makes this whole exercise urgent rather than prudent.

## The charter in practice

The remaining chapters use the charter as a vocabulary. A component is described in
terms of which properties it upholds and which it cannot, because a system that
claims all five and delivers three is worse than one that claims three and delivers
three. Chapter 22 is explicit about the two properties the current implementation
does not deliver in full, and why.
