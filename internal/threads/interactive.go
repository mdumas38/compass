package threads

import (
	"bufio"
	"fmt"
	"io"
	"strings"
)

// InteractiveCreator guides users through thread creation with structured input
type InteractiveCreator struct {
	in  io.Reader
	out io.Writer
}

// NewInteractiveCreator creates a new guided creator
func NewInteractiveCreator(in io.Reader, out io.Writer) *InteractiveCreator {
	return &InteractiveCreator{
		in:  in,
		out: out,
	}
}

// PromptForThread walks through structured thread creation
func (ic *InteractiveCreator) PromptForThread() (*ThreadCreationInput, error) {
	reader := bufio.NewReader(ic.in)

	// Step 1: Category
	fmt.Fprintf(ic.out, "\n📌 Select primary category:\n")
	category, err := ic.promptCategory(reader)
	if err != nil {
		return nil, err
	}

	// Step 2: Subcategory
	fmt.Fprintf(ic.out, "\n📎 Select subcategory (optional, or press Enter to skip):\n")
	subcategory, err := ic.promptSubcategory(reader, category)
	if err != nil {
		return nil, err
	}

	// Step 3: Intent Descriptors
	fmt.Fprintf(ic.out, "\n⚡ Select intent descriptors (optional):\n")
	descriptors, err := ic.promptDescriptors(reader)
	if err != nil {
		return nil, err
	}

	// Step 4: Thread name/label
	fmt.Fprintf(ic.out, "\n📝 Thread name (3–6 words recommended):\n> ")
	name, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return nil, err
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("thread name is required")
	}

	// Step 5: Optional description/notes
	fmt.Fprintf(ic.out, "\n📄 Description or intent (optional, press Enter to skip):\n> ")
	description, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return nil, err
	}
	description = strings.TrimSpace(description)

	// Collect as notes since description and notes serve similar purpose
	fmt.Fprintf(ic.out, "\n💭 Additional notes (optional):\n> ")
	notes, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return nil, err
	}
	notes = strings.TrimSpace(notes)

	return &ThreadCreationInput{
		Name:               name,
		Description:        description,
		Category:           category,
		Subcategory:        subcategory,
		IntentDescriptors:  descriptors,
		Notes:              notes,
	}, nil
}

func (ic *InteractiveCreator) promptCategory(reader *bufio.Reader) (Category, error) {
	for {
		for i, cat := range AllCategories {
			fmt.Fprintf(ic.out, "  [%d] %s\n", i+1, cat)
		}
		fmt.Fprintf(ic.out, "> ")

		input, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return "", err
		}

		input = strings.TrimSpace(input)
		if input == "" {
			fmt.Fprintf(ic.out, "⚠️  Selection required\n")
			continue
		}

		var choice int
		_, err = fmt.Sscanf(input, "%d", &choice)
		if err != nil || choice < 1 || choice > len(AllCategories) {
			fmt.Fprintf(ic.out, "⚠️  Invalid selection\n")
			continue
		}

		return AllCategories[choice-1], nil
	}
}

func (ic *InteractiveCreator) promptSubcategory(reader *bufio.Reader, cat Category) (*Subcategory, error) {
	subs := GetSubcategoriesForCategory(cat)
	if len(subs) == 0 {
		return nil, nil
	}

	for {
		for i, sub := range subs {
			fmt.Fprintf(ic.out, "  [%d] %s\n", i+1, sub)
		}
		fmt.Fprintf(ic.out, "  [0] Skip\n")
		fmt.Fprintf(ic.out, "> ")

		input, err := reader.ReadString('\n')
		if err != nil && err != io.EOF {
			return nil, err
		}

		input = strings.TrimSpace(input)
		if input == "" || input == "0" {
			return nil, nil
		}

		var choice int
		_, err = fmt.Sscanf(input, "%d", &choice)
		if err != nil || choice < 1 || choice > len(subs) {
			fmt.Fprintf(ic.out, "⚠️  Invalid selection\n")
			continue
		}

		return &subs[choice-1], nil
	}
}

func (ic *InteractiveCreator) promptDescriptors(reader *bufio.Reader) ([]IntentDescriptor, error) {
	selected := make(map[int]bool)
	fmt.Fprintf(ic.out, "(Select with space-separated numbers, or press Enter to skip)\n")
	for i, desc := range AllDescriptors {
		fmt.Fprintf(ic.out, "  [%d] %s\n", i+1, desc)
	}
	fmt.Fprintf(ic.out, "> ")

	input, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return nil, err
	}

	input = strings.TrimSpace(input)
	if input == "" {
		return []IntentDescriptor{}, nil
	}

	var result []IntentDescriptor
	parts := strings.Fields(input)
	for _, part := range parts {
		var choice int
		_, err := fmt.Sscanf(part, "%d", &choice)
		if err != nil || choice < 1 || choice > len(AllDescriptors) {
			fmt.Fprintf(ic.out, "⚠️  Invalid selection: %s\n", part)
			continue
		}
		if !selected[choice] {
			selected[choice] = true
			result = append(result, AllDescriptors[choice-1])
		}
	}

	return result, nil
}

// ThreadCreationInput holds all data for thread creation
type ThreadCreationInput struct {
	Name              string
	Description       string
	Category          Category
	Subcategory       *Subcategory
	IntentDescriptors []IntentDescriptor
	Notes             string
}
