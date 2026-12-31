# Letters: whose address they come from, asking for an invitation, what the first friend waits for (hgm-fk927p, Dec 31)

Nothing here is switched on. Each step that changes the DNS, the relay or the site needs the user's yes; none of them costs money.

## How it is

- The relay's letters (the sign-in, reports of problems) go through Resend from `login@hegemon.semenov.ai`: `RESEND_KEY` and `MAIL_FROM` in its environment (`relay/accounts.go`, `loadMail`). The address is only a setting, no code changes with it.
- Somebody new sees "Lunokod" from a domain they've never heard of, with a link to `lunokod.semenov.ai`. It works, but looks like phishing.
- Resend's free plan ([limits](https://resend.com/docs/knowledge-base/account-quotas-and-limits), looked at on Dec 31): 100 letters a day, 3,000 a month, **3 domains**, for the account as a whole. Two domains are taken, so `lunokod.app` is the third and last.
  Over the limit it answers 429 and keeps nothing: a sign-in says that the letter wasn't sent, a report waits on the relay's disk. The relay itself stops earlier: some 100 sign-in letters and 30 reports a day (`docs/devices.md`, `docs/control.md`).
- `lunokod.app` had no mail records at all on Dec 31: no MX, SPF, DKIM or DMARC. Nothing to clash with.

## Moving to login@lunokod.app

1. At Resend: Domains, Add, `lunokod.app`, region eu-west-1 as the others. It shows the records with their values; the DKIM key is new.
2. In Cloudflare, zone `lunokod.app`, all "DNS only", with the comment "Resend: Lunokod letters", exactly as Resend shows them. By the other domain's, they should be:

   | Name | Type | Value |
   | --- | --- | --- |
   | `resend._domainkey` | TXT | `p=…`, the key from Resend |
   | `send` | MX, 10 | `feedback-smtp.eu-west-1.amazonses.com` |
   | `send` | TXT | `v=spf1 include:amazonses.com ~all` |
   | `rsend` | CNAME | what Resend shows |
   | `_dmarc` | TXT | `v=DMARC1; p=none;` (ours to add: Resend works without it, mail services trust more with it) |

3. "Verify" at Resend: minutes as a rule, up to 72 hours.
4. A new key there, "lunokod", that may only send and only from `lunokod.app`: the one in place is bound to the old domain. It goes straight into the relay's environment and nowhere else.
5. From `relay/`: `homebase env set RESEND_KEY=… "MAIL_FROM=Lunokod <login@lunokod.app>" --prod >/dev/null`. The relay starts anew by that, devices come back by themselves.
6. A sign-in to an address at Gmail and one elsewhere: the letter comes, not into spam; in Gmail's "Show original" SPF, DKIM and DMARC say PASS.
7. After a week without trouble the old key and domain can go from Resend, which frees a place; the old records from the DNS then too. To go back before that: the two old values.

The link in the letter stays on `lunokod.semenov.ai` (`PUBLIC_URL`). The relay could have an address under `lunokod.app` as well, but that's a thing of its own: the site is on the bare domain.

## Asking for an invitation

Now the README and the site say "by invitation" and not how to ask. **Proposed: an address, `hello@lunokod.app`**, by Cloudflare's Email Routing: letters to it are passed on to the user's own mailbox, whose address is seen nowhere.
Free, incoming mail without a limit ([prices](https://developers.cloudflare.com/email-service/platform/pricing/)); no code, no server, no account for whoever asks.

- **To switch it on** (the user, in Cloudflare: Email, Email Routing, zone `lunokod.app`): the rule `hello` → their mailbox, then the link in the letter that Cloudflare sends to that mailbox.
  It adds MX and TXT (SPF, DKIM) at the domain's root by itself. Resend's are at `send` and `resend._domainkey`, so both live side by side.
- **Answering**: a plain reply from the mailbox shows its real address. It isn't needed: the invitation itself comes from Apple (TestFlight, the asker's address typed in there).
  To answer in words, Gmail's "Send mail as" `hello@lunokod.app` through Resend's SMTP, with a key of its own, once the domain is there.
- **With it on, into the privacy policy** (all eight languages, its date too): a letter to that address goes through Cloudflare to the maker's mailbox, and is kept as long as it takes to answer and invite.
  And at the policy's top the address as a third way to write to us: now there's only the app and GitHub, open to all.

Turned down: a form on the relay (a page, limits, translations and spam to look after, for a few letters); a GitHub issue (an account is needed, and the address for TestFlight would stand there for everybody); a form of Google's or the like (one more company that gets the addresses).

### Ready texts

Only after a letter to the address has come through. README.md, instead of the second line of the quote under "Install":

```md
> To get an invitation, write to [hello@lunokod.app](mailto:hello@lunokod.app?subject=Lunokod%20invitation) from the address of your Apple Account: which device you have and which agent you use.
> Without one you can [build an app or the browser page from the sources](#without-an-invitation).
```

The site, a line of its own at the end of `.apps` (`src/page.html`, `src/lang/*.json`; `{mail}` is the link), by a task there:

| | |
| --- | --- |
| en | Want in? Write to {mail}: which device you have and which agent you use. |
| ru | Хотите попробовать? Напишите на {mail}, какое у вас устройство и каким агентом пользуетесь. |
| de | Möchtest du dabei sein? Schreib an {mail}, welches Gerät du hast und welchen Agenten du nutzt. |
| fr | Envie d’essayer ? Écrivez à {mail} en précisant votre appareil et l’agent que vous utilisez. |
| es | ¿Quieres probarlo? Escribe a {mail} y cuéntanos qué dispositivo tienes y qué agente usas. |
| pt-BR | Quer participar? Escreva para {mail} contando qual é o seu aparelho e qual agente você usa. |
| ja | 試してみたい方は、お使いのデバイスとエージェントを書いて {mail} までご連絡ください。 |
| ko | 써 보고 싶으시면 사용하는 기기와 에이전트를 적어 {mail}로 보내 주세요. |

## What the first friend waits for

In this order, each with the user's yes:

1. **`REPORT_MAIL` on the relay** (`docs/mine.md`). What's deployed takes reports since the evening of Dec 31, but has nowhere to send them: they wait on its disk, a month at most, and the app says "Sent" all the same.
   Set, those that wait go out at once. Beside it `homebase env unset OPENROUTER_KEY --prod`: nothing reads it any more. And `homebase deploy`, for the commands with their path and the new words of the policy.
2. **A release of the server, 0.1.2 or higher** (`docs/release.md`). 0.1.1 still sends the start of a new project's first message to the relay, which no longer knows that call: it answers 404, keeps nothing, and the name is made up.
   The privacy policy says nothing of it (README.md and the manual do). 0.1.1 can't delete a project on macOS 13 and 14 either: it refuses, nothing is lost. Afterwards the exception for 0.1.1 goes from README.md and `manual/en` (`privacy.md`, `what-is-lunokod.md`).
3. **The app on their iPhone**: TestFlight (`docs/release.md`, For TestFlight), or for now the page at `https://web.lunokod.app`, which needs the server of step 2.
4. The address for invitations, then the README and the site.
5. Letters from `lunokod.app`: nicer, and nobody needs it to begin, as the email is optional.

Money: none of it costs any. TestFlight is part of the Apple Developer Program, which is paid for by the year already.
