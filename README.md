<div align="center">

# 🕵️‍♂️ MX Lookup Tool 

**A command-line tool that performs DNS MX lookups to discover a domain's mail servers.** *Built with Go • Sorts MX records by priority • Resolves IPv4/IPv6 addresses*

<p align="center">
  <img alt="Go" src="https://img.shields.io/badge/Go-1.XX+-00ADD8?logo=go&logoColor=white">
  <img alt="Protocol" src="https://img.shields.io/badge/Protocol-DNS-blue">
  <img alt="Records" src="https://img.shields.io/badge/Records-MX%20%2B%20A-success">
  <img alt="Resolver" src="https://img.shields.io/badge/Resolver-OS%20Level-green">
  <img alt="License" src="https://img.shields.io/badge/License-MIT-yellow">
</p>

</div>

---

## 🎬 See it in action

https://github.com/user-attachments/assets/63c90f95-0770-4e89-881b-f2b56324b6d7

*A live run: domain input → MX lookup → priority sort → IP resolution for each mail server.*

---

## Why This Project Exists

When you send an email to:

```text
alice@example.com
```

the sender first asks the **Domain Name System (DNS)**:

> **"Which mail server accepts email for this domain?"**

DNS answers that question using **MX (Mail Exchange) records**.

This tool makes that discovery process visible by:

* Looking up a domain's MX records
* Sorting mail servers by priority
* Resolving each mail server to its IPv4/IPv6 addresses

It's the same process every **Mail Transfer Agent (MTA)** performs before establishing an SMTP connection.

---

## Getting started

**1. Clone the repository**

```bash
git clone https://github.com/<your-username>/mx-lookup-tool.git
cd mx-lookup-tool
```

**2. Build the binary**

```bash
go build -o mxlookup
```

**3. Run it:**

```bash
./mxlookup example.com
```

Or run directly without building a binary:

```bash
go run . example.com
```

---

## ⚙️ How It Works

When an email is sent to a recipient such as:

```text
alice@example.com
```

the sending mail server must first discover **which server is responsible for receiving email** for `example.com`.

This tool performs that discovery process.

```text
                 example.com
                      │
                      ▼
            DNS MX Record Lookup
                      │
                      ▼
        +--------------------------+
        |  MX Records (Priority)   |
        +--------------------------+
                      │
          Sort by Lowest Preference
                      │
                      ▼
        +--------------------------+
        | Mail Exchanger Hostnames |
        +--------------------------+
                      │
          Resolve A / AAAA Records
                      │
                      ▼
        +--------------------------+
        |     IP Addresses         |
        +--------------------------+
```

In a real email delivery workflow, these IP addresses become the destination for the SMTP connection used to transfer the message.

## Example

```
$ ./mxlookup gmail.com

Domain: gmail.com

MX Records:

1. Host: gmail-smtp-in.l.google.com.
   Priority: 5
   IP Addresses:
    - 142.250.114.26

2. Host: alt1.gmail-smtp-in.l.google.com.
   Priority: 10
   IP Addresses:
    - 142.250.98.27

3. Host: alt2.gmail-smtp-in.l.google.com.
   Priority: 20
   IP Addresses:
    - 172.253.62.26
```

A failed lookup for one host doesn't kill the whole run — it prints the error for that host and continues resolving the rest.

---

## What's implemented

| Capability | Status | Notes |
|---|:---:|---|
| Domain input via CLI argument | ✅ | `./mxlookup <domain>` |
| MX record lookup | ✅ | Via the OS-level DNS resolver |
| Priority-based sorting | ✅ | Ascending `Pref` — matches real mail delivery preference order |
| A/AAAA resolution per host | ✅ | Resolves each mail server to its actual IP(s) |
| Per-host failure isolation | ✅ | One bad host doesn't abort the rest of the list |

## What's intentionally out of scope

| Not implemented | Why |
|---|---|
| Raw DNS wire-protocol implementation (hand-rolled UDP queries) | This reinforces DNS *concepts*, not a DNS-from-scratch build — that's a separate, larger exercise |
| Custom DNS server / resolver selection | Uses the OS's configured resolver only |
| Other record types (`TXT`/SPF, `CNAME`, `DNSSEC`) | Out of scope for MX resolution specifically |
| Caching or TTL awareness | Each run performs a fresh lookup |
| Retry across multiple resolvers on failure | Single resolution path, by design |

---

## Part of a series

Second of three projects built to lock in a deep dive on email systems — from sending, to routing, to receiving:

| Project | What it proves | Status |
|---|---|:---:|
| **[tiny-smtp-client](https://github.com/AhmadHussainRandhawa/tiny-smtp-client)** | Sending mail, from a raw socket up | ✅ Complete |
| **[mx-lookup-go](https://github.com/AhmadHussainRandhawa/mx-lookup-tool)** *(this repo)* | DNS resolution of mail routing (MX + A records) | ✅ Complete |
| **[smtp-server-go](https://github.com/AhmadHussainRandhawa/tiny-smtp-server)** | Receiving mail — including malformed input | ✅ Complete |


---

<div align="center">

**License:** [MIT](./LICENSE)

</div>
