package helper

import (
	"fmt"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMain(m *testing.M) {
	// before unit test
	fmt.Println("Before Unit Test")

	m.Run()

	// after unit test
	fmt.Println("After Unit Test")
}

// Subtest adalah fitur yang memungkinkan kita untuk membuat test yang lebih terstruktur dan terorganisir dengan cara membagi test menjadi beberapa bagian yang lebih kecil.
func TestSubTest(t *testing.T) {
	t.Run("World", func(t *testing.T) {
		result := HelloWorld("World")
		assert.Equal(t, "Hello World", result, "Result must be 'Hello World'")
	})
	t.Run("Universe", func(t *testing.T) {
		result := HelloWorld("Universe")
		assert.Equal(t, "Hello Universe", result, "Result must be 'Hello Universe'")
	})
}

// fungsi test harud diawali Test
// fungsi test harus menerima parameter t *testing.T
// fungsi test tidak boleh mengembalikan nilai apapun
func TestHelloWorld(t *testing.T) {
	result := HelloWorld("World")
	expected := "Hello World"
	if result != expected {
		//t.FailNow()
		// Perbedaan antara t.Fail() dan t.FailNow() adalah t.Fail() akan menandai test sebagai gagal
		// tetapi tetap melanjutkan eksekusi test,
		// sedangkan t.FailNow() akan menghentikan eksekusi test segera setelah menandai test sebagai gagal.

		t.Fatal("Result " + result + " is not equal to expected " + expected)
		// Perbedaan t.Fatal() dengan t.Error() adalah t.Fatal() akan menandai test sebagai gagal dan menghentikan eksekusi test segera setelahnya,
		// sedangkan t.Error() akan menandai test sebagai gagal tetapi tetap melanjutkan eksekusi test.
		// t.Fatal -> t.FailNow() + log message
		// t.Error -> t.Fail() + log message
	}
}

// Perbedaan assert dan require adalah assert akan menandai test sebagai gagal tetapi tetap melanjutkan eksekusi test,
// sedangkan require akan menandai test sebagai gagal dan menghentikan eksekusi test segera setelahnya.
func TestHelloWorldAssertion(t *testing.T) {
	result := HelloWorld("World")
	assert.Equal(t, "Hello World", result, "Result must be 'Hello World'")
	fmt.Printf("TestHelloWorldAssertion: %s\n", result)
}
func TestHelloWorldRequire(t *testing.T) {
	result := HelloWorld("World")
	//require.Equal(t, "Hai World", result, "Result must be 'Hai World'")
	fmt.Printf("TestHelloWorldRequire: %s\n", result)
}

func TestSkip(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Cannot run on Windows")
	}

	result := HelloWorld("World")
	require.Equal(t, "Hello World", result, "Result must be 'Hello World'")
}

func TestHelloWorldTable(t *testing.T) {
	tests := []struct {
		name     string
		request  string
		expected string
	}{
		{
			name:     "World",
			request:  "World",
			expected: "Hello World",
		},
		{
			name:     "Universe",
			request:  "Universe",
			expected: "Hello Universe",
		},
		{
			name:     "Earth",
			request:  "Earth",
			expected: "Hello Earth",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := HelloWorld(test.request)
			assert.Equal(t, test.expected, result, "Result must be '%s'", test.expected)
		})
	}
}

func BenchmarkHelloWorld(b *testing.B) {
	for i := 0; i < b.N; i++ {
		HelloWorld("World")
	}
	fmt.Println("BenchmarkHelloWorld executed")
}

func BenchmarkSubHelloWorld(b *testing.B) {
	b.Run("World", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			HelloWorld("World")
		}
	})
	b.Run("Universe", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			HelloWorld("Universe")
		}
	})
}

func BenchmarkHelloWorldTable(b *testing.B) {
	benchmarks := []struct {
		name    string
		request string
	}{
		{
			name:    "World",
			request: "World",
		},
		{
			name:    "Universe",
			request: "Universe",
		},
		{
			name:    "Earth",
			request: "Earth",
		},
	}

	for _, benchmark := range benchmarks {
		b.Run(benchmark.name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				HelloWorld(benchmark.request)
			}
		})
	}
}
