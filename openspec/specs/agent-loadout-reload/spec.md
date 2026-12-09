# agent-loadout-reload Specification

## Purpose

The reader calling the running agent instance to reload its own loadout - extensions, skills,
prompts and context files - from the chat, without ending the process and without touching the
service or the other chats.

## Requirements

### Requirement: The reader reloads the running instance from the chat

The agent instance serving a chat SHALL answer the command /reload from that chat by reloading its
own keybindings, extensions, skills, prompts, themes and context files, without ending its process.
The reload SHALL reach only the instance that serves the chat the command came from: the service,
the bridge and every other session's host keep running with their runs in flight.

#### Scenario: The reader taps the command in a chat with a live session

- **WHEN** the reader sends /reload in a chat whose session is served by a running agent instance
- **THEN** that instance reloads its loadout and reads the code the deployment now holds
- **AND** no process ends, and no other chat is touched

#### Scenario: The command is not a message to the model

- **WHEN** /reload is answered
- **THEN** the instance consumes the command itself and no model run is opened for it

### Requirement: A reload waits for the answer in flight

A reload SHALL NOT cut the answer a run is writing: when the instance is mid-run when the command
arrives, the reload SHALL happen once that run has settled, and the reader receives the answer the
run was writing.

#### Scenario: The command arrives during a run

- **WHEN** /reload arrives while the instance is streaming an answer
- **THEN** the answer in flight is delivered in full, and the reload follows it

### Requirement: The reload leaves its fact in the journal

The reload SHALL be recorded in the journal of the instance that performed it - the reload that
took, and the refusal that named its reason when the host gave no reload - so the reader can read
back what happened with /logs.

#### Scenario: The reload takes

- **WHEN** the instance reloads its loadout
- **THEN** one journal line records the reload with the moment it happened

#### Scenario: The host offers no reload

- **WHEN** the command is answered where the host's command context carries no reload
- **THEN** the refusal names that fact and is recorded in the journal, and nothing else moved
