//! Reading and editing Imperialism 2 saved game files.
//!
//! The layout below was worked out from the example saves in `examples/`
//! and is described in `examples/FORMAT.md`.
//!
//! A save holds one record per nation. A record starts with the nation's
//! name written twice as a length-prefixed string, then the nation's index
//! as a 16-bit little-endian number, then the bytes `ff ff`. In the record
//! of the human player the name has a leading space (`" England"`).
//!
//! In a great power's record:
//! * the treasury is a 32-bit little-endian number, 0x52 bytes after the
//!   `ff ff` that follows the names;
//! * the warehouse is a block of 23 16-bit big-endian numbers that starts
//!   0x20C bytes after the 48 byte marker [`WAREHOUSE_MARKER`], which
//!   appears once in each great power's record. The distance from the
//!   treasury to the marker changes as a game goes on.

use anyhow::{Context, Result, anyhow, bail, ensure};

/// The resources in the order the game stores them.
pub const RESOURCES: [Resource; 23] = [
    Resource::new("wool", "Wool"),
    Resource::new("timber", "Timber"),
    Resource::new("tin", "Tin"),
    Resource::new("copper", "Copper"),
    Resource::new("iron-ore", "Iron ore"),
    Resource::new("coal", "Coal"),
    Resource::new("cotton", "Cotton"),
    Resource::new("sugar-cane", "Sugar cane"),
    Resource::new("tobacco", "Tobacco"),
    Resource::new("fur", "Fur"),
    Resource::new("horses", "Horses"),
    Resource::new("fabric", "Fabric"),
    Resource::new("lumber", "Lumber"),
    Resource::new("paper", "Paper"),
    Resource::new("bronze", "Bronze"),
    Resource::new("cast-iron", "Cast iron"),
    Resource::new("steel", "Steel"),
    Resource::new("refined-sugar", "Refined sugar"),
    Resource::new("cigars", "Cigars"),
    Resource::new("hats", "Hats"),
    Resource::new("grain", "Grain"),
    Resource::new("fish", "Fish"),
    Resource::new("livestock", "Livestock"),
];

/// The nations a human can play. Only their records are searched for.
pub const GREAT_POWERS: [&str; 6] = [
    "France", "England", "Sweden", "Holland", "Portugal", "Spain",
];

/// The largest treasury the editor will write. The game may treat the
/// number as signed, so values above `i32::MAX` are refused.
pub const MAX_MONEY: u32 = i32::MAX as u32;

/// The largest stock of one resource the editor will write. The game may
/// treat the number as signed, so values above `i16::MAX` are refused.
pub const MAX_RESOURCE: u16 = i16::MAX as u16;

/// Every save starts with these bytes.
const MAGIC: &[u8] = b"IBMAa";

/// Twelve 32-bit little-endian numbers found once in each great power's
/// record, a fixed distance before its warehouse.
const WAREHOUSE_MARKER: [u8; 48] = [
    0x03, 0, 0, 0, 0x0c, 0, 0, 0, 0x10, 0, 0, 0, 0x0b, 0, 0, 0, 0x07, 0, 0, 0, 0x02, 0, 0, 0, 0x04,
    0, 0, 0, 0x00, 0, 0, 0, 0x03, 0, 0, 0, 0x05, 0, 0, 0, 0x01, 0, 0, 0, 0x06, 0, 0, 0,
];

/// Treasury offset, counted from the end of the record header.
const MONEY_FROM_HEADER: usize = 0x52;

/// Warehouse offset, counted from the start of [`WAREHOUSE_MARKER`].
const RESOURCES_FROM_MARKER: usize = 0x20C;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct Resource {
    /// The name used on the command line, such as `iron-ore`.
    pub key: &'static str,
    /// The name shown to people, such as `Iron ore`.
    pub label: &'static str,
}

impl Resource {
    const fn new(key: &'static str, label: &'static str) -> Self {
        Self { key, label }
    }
}

/// A nation record found in a save.
#[derive(Debug, Clone, PartialEq, Eq)]
pub struct Nation {
    pub name: String,
    pub index: u16,
    pub is_player: bool,
    /// Offset of the record's first byte.
    pub start: usize,
    /// Offset of the first byte after the record header (names, index, `ff ff`).
    pub body: usize,
}

/// Where the editable fields of one nation are in the file.
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub struct Layout {
    pub money: usize,
    pub resources: usize,
}

/// A saved game held in memory.
pub struct Save {
    data: Vec<u8>,
    nations: Vec<Nation>,
}

impl Save {
    pub fn from_bytes(data: Vec<u8>) -> Result<Self> {
        ensure!(
            data.starts_with(MAGIC),
            "this does not look like an Imperialism 2 saved game (it does not start with {:?})",
            String::from_utf8_lossy(MAGIC)
        );
        let nations = find_nations(&data);
        ensure!(
            !nations.is_empty(),
            "no nation records were found in this saved game"
        );
        Ok(Self { data, nations })
    }

    pub fn bytes(&self) -> &[u8] {
        &self.data
    }

    pub fn nations(&self) -> &[Nation] {
        &self.nations
    }

    /// The nation the human is playing.
    pub fn player(&self) -> Result<&Nation> {
        let players: Vec<_> = self.nations.iter().filter(|n| n.is_player).collect();
        match players.as_slice() {
            [one] => Ok(one),
            [] => bail!("could not tell which nation the player is; name it with --country"),
            _ => bail!(
                "more than one nation looks like the player ({}); name one with --country",
                players
                    .iter()
                    .map(|n| n.name.as_str())
                    .collect::<Vec<_>>()
                    .join(", ")
            ),
        }
    }

    /// Finds a great power by name, ignoring case.
    pub fn nation(&self, name: &str) -> Result<&Nation> {
        self.nations
            .iter()
            .find(|n| n.name.eq_ignore_ascii_case(name.trim()))
            .ok_or_else(|| {
                anyhow!(
                    "no nation called {name:?} in this saved game; expected one of: {}",
                    GREAT_POWERS.join(", ")
                )
            })
    }

    /// Works out where the treasury and warehouse of `nation` are.
    pub fn layout(&self, nation: &Nation) -> Result<Layout> {
        let money = nation.body + MONEY_FROM_HEADER;
        ensure!(
            money + 4 <= self.data.len(),
            "the record for {} is cut short",
            nation.name
        );

        let end = self
            .nations
            .iter()
            .map(|n| n.start)
            .filter(|&s| s > nation.start)
            .min()
            .unwrap_or(self.data.len());
        let record = &self.data[nation.body..end];
        let markers: Vec<usize> = record
            .windows(WAREHOUSE_MARKER.len())
            .enumerate()
            .filter(|(_, w)| *w == WAREHOUSE_MARKER)
            .map(|(i, _)| nation.body + i)
            .collect();
        let marker = match markers.as_slice() {
            [one] => *one,
            [] => bail!("could not find the warehouse of {}", nation.name),
            _ => bail!(
                "the record for {} has an unexpected layout; nothing was changed",
                nation.name
            ),
        };
        let resources = marker + RESOURCES_FROM_MARKER;
        ensure!(
            marker >= money + 4 && resources + 2 * RESOURCES.len() <= end,
            "the record for {} has an unexpected layout; nothing was changed",
            nation.name
        );

        Ok(Layout { money, resources })
    }

    pub fn money(&self, layout: Layout) -> u32 {
        let b = &self.data[layout.money..layout.money + 4];
        u32::from_le_bytes([b[0], b[1], b[2], b[3]])
    }

    pub fn set_money(&mut self, layout: Layout, amount: u32) -> Result<()> {
        ensure!(
            amount <= MAX_MONEY,
            "money must be at most {MAX_MONEY}, not {amount}"
        );
        self.data[layout.money..layout.money + 4].copy_from_slice(&amount.to_le_bytes());
        Ok(())
    }

    pub fn resources(&self, layout: Layout) -> [u16; RESOURCES.len()] {
        std::array::from_fn(|i| {
            let o = layout.resources + 2 * i;
            u16::from_be_bytes([self.data[o], self.data[o + 1]])
        })
    }

    pub fn set_resource(&mut self, layout: Layout, index: usize, amount: u16) -> Result<()> {
        let resource = RESOURCES
            .get(index)
            .with_context(|| format!("there is no resource number {index}"))?;
        ensure!(
            amount <= MAX_RESOURCE,
            "{} must be at most {MAX_RESOURCE}, not {amount}",
            resource.label
        );
        let o = layout.resources + 2 * index;
        self.data[o..o + 2].copy_from_slice(&amount.to_be_bytes());
        Ok(())
    }
}

/// Finds the great powers' records: `len name len name index(u16 le) ff ff`.
fn find_nations(data: &[u8]) -> Vec<Nation> {
    let mut nations = Vec::new();
    let mut i = 0;
    while i < data.len() {
        if let Some(nation) = nation_at(data, i) {
            i = nation.body;
            nations.push(nation);
        } else {
            i += 1;
        }
    }
    nations
}

fn nation_at(data: &[u8], start: usize) -> Option<Nation> {
    let (raw, index, body) = header_at(data, start)?;
    let name = raw.trim_start_matches(' ');
    if !GREAT_POWERS.contains(&name) {
        return None;
    }
    Some(Nation {
        name: name.to_string(),
        index,
        is_player: raw.starts_with(' '),
        start,
        body,
    })
}

/// Reads a record header of any nation, great power or not, at `start`.
/// Returns the name as stored, the nation's index and the offset just past
/// the header.
fn header_at(data: &[u8], start: usize) -> Option<(&str, u16, usize)> {
    let len = *data.get(start)? as usize;
    if !(3..=32).contains(&len) {
        return None;
    }
    let first = data.get(start + 1..start + 1 + len)?;
    let second_start = start + 1 + len;
    if data.get(second_start) != Some(&(len as u8)) {
        return None;
    }
    let second = data.get(second_start + 1..second_start + 1 + len)?;
    if first != second {
        return None;
    }
    let after = second_start + 1 + len;
    let tail = data.get(after..after + 4)?;
    if tail[2..] != [0xff, 0xff] {
        return None;
    }
    let raw = std::str::from_utf8(first).ok()?;
    if !raw.bytes().all(|b| b.is_ascii_alphabetic() || b == b' ') {
        return None;
    }
    Some((raw, u16::from_le_bytes([tail[0], tail[1]]), after + 4))
}
