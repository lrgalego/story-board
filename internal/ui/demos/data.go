package demos

import "story-board/internal/ui/components"

// TablePeople is the in-memory dataset behind the table demo.
var TablePeople = []Person{
	{"Ada Lovelace", "ada@example.com", "Engineer", "active"},
	{"Grace Hopper", "grace@example.com", "Admiral", "active"},
	{"Alan Turing", "alan@example.com", "Researcher", "inactive"},
	{"Katherine Johnson", "katherine@example.com", "Analyst", "active"},
	{"Margaret Hamilton", "margaret@example.com", "Engineer", "active"},
	{"Tim Berners-Lee", "tim@example.com", "Architect", "invited"},
	{"Barbara Liskov", "barbara@example.com", "Professor", "active"},
	{"Donald Knuth", "donald@example.com", "Professor", "inactive"},
	{"Radia Perlman", "radia@example.com", "Engineer", "active"},
	{"Vint Cerf", "vint@example.com", "Architect", "invited"},
	{"Frances Allen", "frances@example.com", "Researcher", "active"},
	{"Dennis Ritchie", "dennis@example.com", "Engineer", "inactive"},
	{"Ken Thompson", "ken@example.com", "Engineer", "active"},
	{"Rob Pike", "rob@example.com", "Engineer", "active"},
	{"Robert Griesemer", "robert@example.com", "Engineer", "invited"},
	{"Bjarne Stroustrup", "bjarne@example.com", "Architect", "active"},
	{"Guido van Rossum", "guido@example.com", "Engineer", "inactive"},
	{"Yukihiro Matsumoto", "matz@example.com", "Engineer", "active"},
	{"Anders Hejlsberg", "anders@example.com", "Architect", "active"},
	{"Brendan Eich", "brendan@example.com", "Engineer", "invited"},
	{"Leslie Lamport", "leslie@example.com", "Researcher", "active"},
	{"Edsger Dijkstra", "edsger@example.com", "Professor", "inactive"},
	{"John Carmack", "john@example.com", "Engineer", "active"},
	{"Lynn Conway", "lynn@example.com", "Researcher", "active"},
	{"Sophie Wilson", "sophie@example.com", "Architect", "invited"},
	{"Hedy Lamarr", "hedy@example.com", "Inventor", "active"},
	{"Claude Shannon", "claude@example.com", "Researcher", "inactive"},
	{"Niklaus Wirth", "niklaus@example.com", "Professor", "active"},
	{"Adele Goldberg", "adele@example.com", "Researcher", "active"},
	{"Ivan Sutherland", "ivan@example.com", "Researcher", "invited"},
	{"Douglas Engelbart", "doug@example.com", "Inventor", "inactive"},
	{"Mary Allen Wilkes", "mary@example.com", "Engineer", "active"},
	{"Gordon Moore", "gordon@example.com", "Founder", "active"},
	{"Jean Bartik", "jean@example.com", "Engineer", "active"},
	{"Betty Holberton", "betty@example.com", "Engineer", "inactive"},
	{"Kathleen Booth", "kathleen@example.com", "Researcher", "invited"},
	{"Konrad Zuse", "konrad@example.com", "Inventor", "inactive"},
	{"John von Neumann", "neumann@example.com", "Professor", "active"},
	{"Annie Easley", "annie@example.com", "Analyst", "active"},
	{"Evelyn Boyd Granville", "evelyn@example.com", "Analyst", "active"},
}

// ViewerImages backs the image viewer demo.
var ViewerImages = []components.ViewerImage{
	{Src: "/static/images/img-1.svg", Caption: "Dunes at dusk"},
	{Src: "/static/images/img-2.svg", Caption: "Forest canopy"},
	{Src: "/static/images/img-3.svg", Caption: "Sunset ridge"},
	{Src: "/static/images/img-4.svg", Caption: "Nebula field"},
	{Src: "/static/images/img-5.svg", Caption: "Lagoon shallows"},
	{Src: "/static/images/img-6.svg", Caption: "Meadow morning"},
}
