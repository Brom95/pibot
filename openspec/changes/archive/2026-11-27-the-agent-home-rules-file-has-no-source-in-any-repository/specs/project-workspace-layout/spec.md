## ADDED Requirements

### Requirement: No rules file is installed into the agent home

The installer SHALL write no rules file into the agent home and SHALL keep no install-record line for one. A record
line left by a machine that did install one SHALL be removed when the installer is re-run from a unit's checkout,
and the agent surface reading SHALL count no gone source for a rules file. The machine-wide rules text SHALL have
one source, and that source is a file a repository on this machine holds.

#### Scenario: A record line names a rules file whose source checkout is gone

- **WHEN** the installer is re-run on a machine whose install record still carries a rules file installed from a
  checkout that no longer exists
- **THEN** the record no longer carries that line, and the agent surface reading counts no gone source for a rules
  file

#### Scenario: A run asks where the machine-wide rules come from

- **WHEN** a run asks for the source of the rules text it was greeted with
- **THEN** the answer names a path inside a repository this machine holds, and a clean install of that checkout
  reproduces the same text