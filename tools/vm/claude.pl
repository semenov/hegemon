#!/usr/bin/perl
# tools/claude-mock.py for a Mac with nothing on it: there's no Python there, but there's Perl. Only what the virtual Mac's checks need:
# the commands of the last message, <<<[{"cmd": "ls"}, {"say": "text"}]>>>, really run, or the message said back.
use strict; use warnings; no warnings "uninitialized"; use JSON::PP; use Cwd;
$| = 1;
my $json = JSON::PP->new->utf8->canonical;
if (($ARGV[0] // '') eq '--version') { print "2.1.358 (Claude Code)\n"; exit }
if (join(' ', map { $_ // '' } @ARGV[0, 1]) eq 'auth status') { print '{"loggedIn": true, "authMethod": "stand-in", "subscriptionType": "max"}', "\n"; exit }
my ($session, $replay, $n) = ('00000000-0000-4000-8000-000000000001', 0, 0);
for my $i (0 .. $#ARGV) {
  $session = $ARGV[$i + 1] if $ARGV[$i] eq '--resume' || $ARGV[$i] eq '--session-id';
  $replay = 1 if $ARGV[$i] eq '--replay-user-messages';
}
sub out { my %m = @_; $m{session_id} = $session; $m{uuid} = sprintf('00000000-0000-4000-9000-%06d%06d', $$ % 1e6, ++$n); print $json->encode(\%m), "\n" }
sub assistant { out(type => 'assistant', parent_tool_use_id => undef, message => { id => "msg_$$" . "_$n", role => 'assistant', content => [shift] }) }
while (my $line = <STDIN>) {
  my $m = $json->decode($line);
  if ($m->{type} eq 'control_request') {
    my $r = ($m->{request}{subtype} // '') eq 'initialize' ? { models => [] } : {};
    print $json->encode({ type => 'control_response', response => { subtype => 'success', request_id => $m->{request_id}, response => $r } }), "\n";
    next;
  }
  next if $m->{type} ne 'user';
  out(type => 'system', subtype => 'init', model => 'claude-haiku-5-5', cwd => getcwd(), tools => ['Bash'], permissionMode => 'auto');
  out(%$m, isReplay => JSON::PP::true) if $replay;
  my $c = $m->{message}{content};
  my $text = ref $c ? join("\n", map { $_->{text} // '' } @$c) : $c;
  my @found = $text =~ /<<<(.*?)>>>/sg;
  my $steps = @found ? JSON::PP->new->decode($found[-1]) : [{ say => 'Heard: ' . substr($text, -200) }];
  my $last = '';
  for my $s (@$steps) {
    if (defined $s->{cmd}) {
      my $id = "toolu_$$" . "_$n";
      assistant({ type => 'tool_use', id => $id, name => 'Bash', input => { command => $s->{cmd}, description => 'Run a step of the stand-in' } });
      open(my $p, '-|', '/bin/sh', '-c', "exec 2>&1; $s->{cmd}") or die; local $/; my $o = <$p> // ''; my $bad = !close $p;
      out(type => 'user', parent_tool_use_id => undef, message => { role => 'user', content => [
        { type => 'tool_result', tool_use_id => $id, content => substr($o, -4000), is_error => $bad ? JSON::PP::true : JSON::PP::false }] });
    } else { $last = $s->{say}; assistant({ type => 'text', text => $last }) }
  }
  out(type => 'result', subtype => 'success', is_error => JSON::PP::false, result => $last, duration_ms => 10, num_turns => 1, total_cost_usd => 0,
    usage => { input_tokens => 10, output_tokens => 5 });
}
